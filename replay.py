"""Rebuild the saved Go implementations and repeat the measurements locally."""
import argparse
import csv
import random
import statistics
import subprocess
import sys
import tempfile
from collections import defaultdict
from pathlib import Path
from shutil import copyfile, copytree

ROOT = Path(__file__).resolve().parent
ARMS = ('with-id', 'without-id')
ROWS = ('Update', 'Rewrite', 'Scroll', 'OffCursor', 'Repaint')
EXTRA = ('EveryRow', 'Wide')


def selected(arm):
    return (ROOT / arm / 'selected').read_text().strip()


def prepare(dst, arm, checks=False, rows=False):
    copytree(ROOT / 'starter', dst)
    if checks:
        copyfile(ROOT / 'verify_test.go', dst / 'verify_test.go')
        if arm != 'without-id':
            copyfile(ROOT / 'retag_test.go', dst / 'retag_test.go')
    if arm == 'without-id':
        patches = ['without-id.patch']
        if checks:
            patches.append('verify.patch')
        for name in patches:
            subprocess.run(['patch', '-s', '-p0'], input=(ROOT / name).read_bytes(),
                           cwd=dst, check=True)
    if rows or arm == 'scroll':
        source = (ROOT / 'rows_test.go').read_text()
        if arm == 'without-id':
            source = ''.join(line for line in source.splitlines(True) if 'line.ID =' not in line)
        (dst / 'rows_test.go').write_text(source)
    if arm == 'scroll':
        copyfile(ROOT / 'with-id' / (selected('with-id') + '.txt'), dst / 'update.go')
        if checks:
            copyfile(ROOT / 'sweep_test.go', dst / 'sweep_test.go')


def variants(arm, dst, rows):
    yield 'start', (dst / 'update.go').read_text()
    if arm != 'scroll':
        yield 'reuse', (ROOT / 'reuse.txt').read_text()
    for p in sorted((ROOT / arm).glob('*.txt')):
        if not rows or p.stem in ('01', selected(arm)):
            yield p.stem, p.read_text()
    if arm == 'scroll':
        source = (ROOT / 'with-id' / (selected('with-id') + '.txt')).read_text()
        anchor = '\t\t// Try the cursor row first'
        assert source.count(anchor) == 1
        copyfile(ROOT / 'shift.go', dst / 'shift.go')
        yield 'aligned', source.replace(anchor, '\t\tc.align(lines)\n' + anchor)


def workloads(arm, version, rows):
    if rows:
        return ROWS
    if arm == 'scroll':
        return ROWS + EXTRA + ('Retag', 'Sweep')
    if version not in ('start', 'reuse', '01', selected(arm)):
        return ('Update',)
    return ('Update', 'OffCursor', 'Repaint') + EXTRA + (('Retag',) if arm == 'with-id' else ())


def build(work, args):
    programs = {}
    for arm in (('scroll',) if args.scroll else ARMS):
        dst = work / arm
        prepare(dst, arm, checks=True, rows=args.rows)
        for name, source in variants(arm, dst, args.rows):
            print(arm, name, file=sys.stderr, flush=True)
            (dst / 'update.go').write_text(source)
            binary = work / (arm + '-' + name)
            subprocess.run(['go', 'test', '-c', '-o', binary], cwd=dst, check=True)
            subprocess.run([binary], cwd=dst, check=True, stdout=sys.stderr)
            if name in (selected(arm), 'aligned') and args.race:
                subprocess.run(['go', 'test', '-race', '-count=1'], cwd=dst, check=True,
                               stdout=sys.stderr)
            programs[arm, name] = binary
        assert (arm, selected(arm)) in programs
    return programs


def run(programs, args):
    out = csv.writer(sys.stdout, lineterminator='\n')
    out.writerow(['round', 'arm', 'version', 'workload', 'iterations', 'ns', 'bytes', 'allocs'])
    order = list(programs)
    rng = random.Random(8301)
    for i in range(args.rounds):
        rng.shuffle(order)
        for arm, version in order:
            binary = programs[arm, version]
            expected = workloads(arm, version, args.rows)
            pattern = '^Benchmark(' + '|'.join(expected) + ')$'
            result = subprocess.check_output([binary, '-test.run=^$', '-test.bench='+pattern,
                                              '-test.benchmem', '-test.benchtime='+args.duration],
                                             cwd=binary.parent / arm, text=True)
            seen = set()
            for line in result.splitlines():
                if not line.startswith('Benchmark'):
                    continue
                bench, n, ns, _, size, _, allocs, _ = line.split()
                label = bench.split('-')[0][9:]
                seen.add(label)
                out.writerow([i+1, arm, version, label, n, ns, size, allocs])
            if seen != set(expected):
                raise ValueError(result)
            sys.stdout.flush()


def summary(path):
    data = defaultdict(list)
    with path.open() as f:
        for row in csv.DictReader(f):
            key = row['arm'], row['version'], row['workload']
            data[key].append(float(row['ns']))
    for (arm, version, workload), samples in sorted(data.items()):
        t = statistics.median(samples)
        base = statistics.median(data[arm, 'start', workload])
        print(f'{arm:12} {version:7} {workload:10} {t:9g} ns {base/t:7.2f}x')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--rounds', type=int, default=7)
    parser.add_argument('--duration', default='200ms')
    group = parser.add_mutually_exclusive_group()
    group.add_argument('--rows', action='store_true')
    group.add_argument('--scroll', action='store_true')
    parser.add_argument('--race', action='store_true')
    parser.add_argument('--summary', type=Path)
    parser.add_argument('--starter', choices=ARMS + ('scroll',))
    parser.add_argument('--dest', type=Path)
    args = parser.parse_args()
    if args.summary:
        summary(args.summary)
    elif args.starter:
        if not args.dest:
            parser.error('supply a fresh --dest directory')
        prepare(args.dest, args.starter)
    else:
        with tempfile.TemporaryDirectory() as tmp:
            run(build(Path(tmp), args), args)

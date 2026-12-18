"""ComputeHub live probe. Run from stdin, with isolated Python and no bytecode writes."""
import csv
import ctypes as c
import functools
import json
import os
import pwd
import select
import subprocess
import sys
import time


def read(path):
    with open(path, "r", errors="replace") as f:
        return f.read()


def cpu():
    ticks = list(map(int, read("/proc/stat").splitlines()[0].split()[1:9]))
    return sum(ticks), ticks[3] + ticks[4]


def ram():
    data = {row.split(":")[0]: int(row.split()[1]) for row in read("/proc/meminfo").splitlines()}
    return round(100 * (1 - data["MemAvailable"] / data["MemTotal"]))


@functools.lru_cache(maxsize=256)
def username(uid):
    try:
        return pwd.getpwuid(uid).pw_name
    except KeyError:
        return str(uid)


def process(pid, uptime):
    base = "/proc/%d/" % pid
    try:
        stat = read(base + "stat")
        ticks = int(stat[stat.rindex(")") + 2:].split()[19])
        user = username(os.stat(base).st_uid)
        name = read(base + "comm").strip()[:64]
        age = max(0, int(uptime - ticks / os.sysconf("SC_CLK_TCK")))
        return dict(user=user, task=name or "GPU process", seconds=age)
    except (IndexError, OSError, ValueError):
        # PID namespaces, hidepid or a process which exited during the sample.
        return dict(user="?", task="GPU process", seconds=0)


class Process(c.Structure):
    _fields_ = [("pid", c.c_uint), ("used", c.c_ulonglong),
                ("gpu_instance", c.c_uint), ("compute_instance", c.c_uint)]


class Memory(c.Structure):
    _fields_ = [(name, c.c_ulonglong) for name in ("total", "free", "used")]


class Util(c.Structure):
    _fields_ = [("gpu", c.c_uint), ("memory", c.c_uint)]


def nvml():
    lib = c.CDLL("libnvidia-ml.so.1")

    def check(code):
        if code:
            raise RuntimeError("nvml")

    check(lib.nvmlInit_v2())
    count = c.c_uint()
    check(lib.nvmlDeviceGetCount_v2(c.byref(count)))
    if not 1 <= count.value <= 128:
        raise RuntimeError("device count")
    devices = []
    for i in range(count.value):
        dev = c.c_void_p()
        name = c.create_string_buffer(128)
        check(lib.nvmlDeviceGetHandleByIndex_v2(i, c.byref(dev)))
        check(lib.nvmlDeviceGetName(dev, name, len(name)))
        devices.append((dev, name.value.decode(errors="replace")))

    def sample():
        for i, (dev, name) in enumerate(devices):
            util, mem = Util(), Memory()
            check(lib.nvmlDeviceGetUtilizationRates(dev, c.byref(util)))
            check(lib.nvmlDeviceGetMemoryInfo(dev, c.byref(mem)))
            n = c.c_uint(64)
            buf = (Process * n.value)()
            check(lib.nvmlDeviceGetComputeRunningProcesses_v3(dev, c.byref(n), buf))
            yield i, name, util.gpu, mem.used // 1048576, mem.total // 1048576, [p.pid for p in buf[:n.value]]

    return sample


def query(group, fields):
    raw = subprocess.check_output(
        ["nvidia-smi", "--query-" + group + "=" + fields, "--format=csv,noheader,nounits"],
        stdin=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=6)
    return csv.reader(raw.decode().splitlines(), skipinitialspace=True)


def smi():
    apps = {}
    for uuid, pid in query("compute-apps", "gpu_uuid,pid"):
        apps.setdefault(uuid, []).append(int(pid))
    seen = set()
    for i, uuid, name, util, used, total in query("gpu", "index,uuid,name,utilization.gpu,memory.used,memory.total"):
        seen.add(uuid)
        yield int(i), name, int(util), int(used), int(total), apps.get(uuid, [])
    if not seen or set(apps) - seen:
        raise ValueError("incomplete device mapping")


def measure():
    # Linux CPU includes completed nvidia-smi children. RSS is the probe only.
    import resource

    def seconds():
        own = resource.getrusage(resource.RUSAGE_SELF)
        child = resource.getrusage(resource.RUSAGE_CHILDREN)
        return own.ru_utime + own.ru_stime + child.ru_utime + child.ru_stime

    start = time.monotonic()
    baseline = seconds()
    samples = 0
    work = 0.0

    def report(sample_start):
        nonlocal samples, work
        now = time.monotonic()
        elapsed = now - start
        samples += 1
        work += now - sample_start
        if elapsed < 1:
            return None
        peak = resource.getrusage(resource.RUSAGE_SELF).ru_maxrss
        return dict(seconds=int(elapsed), samples=samples, done=elapsed >= 300,
                    cpuPct=round(max(0, seconds() - baseline) * 100 / elapsed, 3),
                    peakKiB=peak, meanMs=round(work * 1000 / samples, 2))

    return report


def main():
    last = cpu()
    try:
        sample = nvml()
    except Exception:
        sample = smi
    time.sleep(.15)
    try:
        report = measure()
    except Exception:
        report = None
    # The local client requests each frame. EOF or a lost heartbeat ends this process.
    while select.select([sys.stdin], [], [], 40)[0] and os.read(0, 1) == b"?":
        if report:
            sample_start = time.monotonic()
        try:
            rows = list(sample())
        except Exception:
            if sample is smi:
                raise
            sample = smi
            rows = list(sample())
        uptime = float(read("/proc/uptime").split()[0])
        cards = []
        for index, name, util, used, total, pids in rows:
            cards.append(dict(index=index, name=name, util=util, usedMiB=used, totalMiB=total,
                              processes=[process(pid, uptime) for pid in sorted(set(pids))]))
        current = cpu()
        load = 1 - (current[1] - last[1]) / max(1, current[0] - last[0])
        last = current
        frame = dict(cpu=round(100 * load), ram=ram(), gpus=cards,
                     source="smi" if sample is smi else "nvml")
        if report:
            try:
                stats = report(sample_start)
                if stats:
                    frame["probe"] = stats
                    if stats["done"]:
                        report = None
            except Exception:
                report = None
        print(json.dumps(frame), flush=True)


if __name__ == "__main__":
    try:
        main()
    except Exception:
        sys.exit(1)

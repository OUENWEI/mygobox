import json, statistics, time, urllib.request
from pathlib import Path

URL='http://127.0.0.1:5050/run'
TESTKIT=Path(__file__).resolve().parents[2]
FIN=json.loads((TESTKIT/'benchmark/compare/results/results.json').read_text())

def api(args, cpu=5_000_000_000, clock=5_000_000_000, mem=512*1024*1024):
    payload={"cmd":[{
        "args":args,
        "env":["PATH=/usr/bin:/bin","GOMAXPROCS=1"],
        "files":[{"content":""},{"name":"stdout","max":65536},{"name":"stderr","max":65536}],
        "cpuLimit":cpu,"clockLimit":clock,"memoryLimit":mem,"procLimit":64,
    }]}
    req=urllib.request.Request(URL,data=json.dumps(payload).encode(),headers={'Content-Type':'application/json'},method='POST')
    t=time.perf_counter()
    with urllib.request.urlopen(req,timeout=30) as r: out=json.loads(r.read().decode())[0]
    wall=(time.perf_counter()-t)*1000
    return wall,out

def rec(test,rep,wall,out):
    return {"test":test,"system":"go-judge","rep":rep,"wall_ms":wall,"status":out.get("status"),
            "cpu_us":out.get("time"),"rss_peak_kb":int(out.get("memory",0))//1024,
            "run_time_us":out.get("runTime"),"exit_status":out.get("exitStatus"),
            "stderr_tail":out.get("files",{}).get("stderr","")[:200]}

for _ in range(3): api(["/w/bench/workload","noop"])
runs=[]
# startup
for i in range(1,21):
    w,o=api(["/w/bench/workload","noop"]); runs.append(rec("startup",i,w,o)); print("startup",i,round(w,2),o.get("status"))
# memory
for i in range(1,11):
    w,o=api(["/w/bench/workload","-ms","100","sleep"]); runs.append(rec("memory",i,w,o)); print("memory",i,round(w,2),o.get("memory"))
# cpu
for i in range(1,11):
    w,o=api(["/w/bench/workload","-ms","200","busy"]); runs.append(rec("cpu",i,w,o)); print("cpu",i,round(w,2),o.get("time"))
# throughput: 6 batches of 20 noop
for b in range(1,7):
    t=time.perf_counter()
    for _ in range(20):
        w,o=api(["/w/bench/workload","noop"])
        if o.get("status")!="Accepted": print("tp error",o)
    wall=(time.perf_counter()-t)*1000
    runs.append({"test":"throughput","system":"go-judge","rep":b,"wall_ms":wall,"runs_per_sec":20*1000/wall})
    print("throughput",b,round(20*1000/wall,2))
# io
for i in range(1,11):
    w,o=api(["/w/bench/workload","-path","/w/bench/io.bin","read"]); runs.append(rec("io",i,w,o)); print("io",i,round(32*1000/w,2),o.get("status"))
# limit
for i in range(1,6):
    w,o=api(["/w/bench/workload","limit"],cpu=1_000_000_000,clock=1_000_000_000); runs.append(rec("limit",i,w,o)); print("limit",i,round(w,2),o.get("status"))
out={"meta":{"system":"go-judge","version":"v1.14.2","patch":"clone3 probe disabled for this host","pre_fork":1,"parallelism":1,"date":"2026-12-07","note":"API-reported memory; not directly comparable to mygobox process-tree RSS"},"runs":runs}
(Path(__file__).resolve().parent/"results"/"go-judge-results.json").write_text(json.dumps(out,indent=2))
print('wrote',len(runs))

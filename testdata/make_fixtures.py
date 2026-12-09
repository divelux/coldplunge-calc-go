"""Writes testdata/cli.tsv: argv (JSON) <TAB> stdout of the Python coldplunge-calc 1.0.0 CLI, for random valid inputs."""
import io, json, random, sys, contextlib
sys.path.insert(0, sys.argv[1])
from coldplunge_calc.__main__ import main
from coldplunge_calc import state_rates
rnd = random.Random(20261209); states = list(state_rates()["states"])
rows = []
def r(a, b, d=1): return str(round(rnd.uniform(a, b), d))
while len(rows) < 6000:
    m = rnd.random() < 0.4; a = ["--metric"] if m else []
    k = rnd.choice(["ice", "volume", "chiller"])
    if k == "ice":
        st = float(r(10, 30) if m else r(50, 90)); tg = float(r(-1, 15) if m else r(32, 60))
        a += ["ice", r(50, 500, 0) if m else r(20, 150, 0), str(st), str(tg)]
        if rnd.random() < .5: a += ["--loss", r(0, 40, 0)]
        if rnd.random() < .7: a += ["--bag", rnd.choice(["5", "7", "10", "20", "3.2", "4.5"])]
        if rnd.random() < .5: a += ["--price", rnd.choice(["2.99", "3", "4.49", "1.5", "0"])]
    elif k == "volume":
        sh = rnd.choice(["round", "rect", "oval"]); h = float(r(50, 120) if m else r(20, 48)); a += ["volume", sh, "--height", str(h), "--depth", r(h * .5, h * 1.05)]
        if sh == "round": a += ["--diameter", r(60, 140) if m else r(24, 55)]
        else: a += ["--length", r(100, 200) if m else r(40, 80), "--width", r(50, 90) if m else r(20, 36)]
        if rnd.random() < .7: a += ["--body", r(40, 130) if m else r(90, 280)]
    else:
        a = ["chiller", r(100, 1500, 0), r(1, 24)]
        if rnd.random() < .6: a += ["--state", rnd.choice(states)]
        elif rnd.random() < .5: a += ["--rate", r(8, 45, 2)]
    buf = io.StringIO(); err = io.StringIO()
    with contextlib.redirect_stdout(buf), contextlib.redirect_stderr(err): code = main(a)
    if code == 0: rows.append(json.dumps(a) + "\t" + json.dumps(buf.getvalue()))
buf = io.StringIO()
with contextlib.redirect_stdout(buf): main(["states"])
rows.append(json.dumps(["states"]) + "\t" + json.dumps(buf.getvalue()))
open("testdata/cli.tsv", "w").write("\n".join(rows) + "\n"); print(len(rows))

import re, sys

# apply_weapons.py DATA.yaml "zap=1.8,1.8,1.8,1.65,1.5 yoyo=1.2,1.2,1.2 bubble=1.25,1.25,1.25"
# Multiplies damage and zapDamage of the listed weapons' levels (level 1 first) and rounds to whole numbers. "none" leaves the file as is.
path, spec = sys.argv[1], sys.argv[2]
mul = {}
absv = {}
for part in spec.split():
    if part == "none":
        continue
    k, v = part.split("=")
    if k.startswith("climax:"):
        cp = "sim/chapters/%s.yaml" % k.split(":")[1]
        hp, dm = v.split(",")
        cs = open(cp).read()
        cs2 = re.sub(r"^climax: \{hpScale: [\d.]+, damageScale: [\d.]+\}$", "climax: {hpScale: %s, damageScale: %s}" % (hp, dm), cs, count=1, flags=re.M)
        assert cs2 != cs or ("hpScale: %s, damageScale: %s}" % (hp, dm)) in cs
        open(cp, "w").write(cs2)
        continue
    if k.startswith("abs:"):
        w, fld = k[4:].split(".")
        absv[(w, fld)] = [int(x) for x in v.split(",")]
        continue
    mul[k] = [float(x) for x in v.split(",")]
lines = open(path).read().split("\n")
cur, lvl, inweapons = None, 0, False
for i, l in enumerate(lines):
    if l == "weapons:":
        inweapons = True
        continue
    if inweapons and l and not l.startswith(" "):
        break
    if m := re.match(r"  - id: (\w+)$", l):
        cur, lvl = m[1], 0
        continue
    if cur and l.startswith("      - {"):
        lvl += 1
        ms = mul.get(cur, [])
        if lvl <= len(ms):
            f = ms[lvl - 1]
            def sub(m):
                return "%s: %s" % (m[1], int(float(m[2]) * f + 0.5))
            lines[i] = re.sub(r"\b(damage|zapDamage): ([\d.]+)", sub, l)
        for (w, fld), vs in absv.items():
            if w == cur and lvl <= len(vs):
                lines[i] = re.sub(r"\b%s: [\d.]+" % fld, "%s: %d" % (fld, vs[lvl - 1]), lines[i])
open(path, "w").write("\n".join(lines))

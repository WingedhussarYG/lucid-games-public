from pathlib import Path as P
import sys
root=P(sys.argv[1])
p=root/'lib/player-growth.ts'
s=p.read_text()
k="if(team===s.club){const row=d.report.rows[p.id]"
assert s.count(k)==1
p.write_text(s.replace(k,'(globalThis as any).__growthTest42?.(s.year,src);'+k))

"""cleanup_old_versions.py <plan.json> [--delete]

Removes exactly the superseded release files and branches named in the plan. Without --delete it only reports.
Everything is checked first: an id, name, size or commit that differs from the plan, or a file to keep that is missing,
stops the run before anything is deleted. Items already gone are skipped, so it can be run again.
"""
import json, os, subprocess, sys, tempfile
from pathlib import Path

plan = json.loads(Path(sys.argv[1]).read_text()); delete = '--delete' in sys.argv[2:]
repo = os.environ['GITHUB_REPOSITORY']; api = f'repos/{repo}'
if repo != plan['repository']: raise SystemExit('This plan is for ' + plan['repository'])
lines = []
def say(text): print(text, flush=True); lines.append(text)
def gh(*args, **kw): return subprocess.run(['gh', *args], check=True, capture_output=True, **kw).stdout
def get(path): return json.loads(gh('api', '--paginate', path))
def finish(code=0):
    if os.environ.get('GITHUB_STEP_SUMMARY'):
        with open(os.environ['GITHUB_STEP_SUMMARY'], 'a') as f: f.write('\n'.join('- ' + l for l in lines) + '\n')
    sys.exit(code)

wrong, jobs, freed = [], [], 0
releases = {r['tag_name']: r for r in get(api + '/releases?per_page=100')}
for want in plan['releases']:
    tag, r = want['tag'], releases.get(want['tag'])
    if r is None:
        if want.get('whole'): say(f'{tag}: 이미 없음'); continue
        wrong.append(f'{tag}: 릴리스가 없음'); continue
    if r['id'] != want['id']: wrong.append(f'{tag}: 릴리스 번호가 다름'); continue
    have = {a['name']: a for a in r['assets']}; old = []
    for a in want['delete']:
        b = have.get(a['name'])
        if b is None: say(f"{tag}/{a['name']}: 이미 없음"); continue
        if (b['id'], b['size']) != (a['id'], a['size']): wrong.append(f"{tag}/{a['name']}: 목록을 만든 뒤 바뀜"); continue
        old.append(b); freed += b['size']
    wrong += [f'{tag}/{n}: 남겨야 할 파일이 없음' for n in want.get('keep', []) if n not in have]
    if want.get('whole'):
        extra = set(have) - {a['name'] for a in want['delete']}
        if extra: wrong.append(f'{tag}: 목록에 없는 파일이 있음 {sorted(extra)}')
    jobs.append((want, r, have, old))
branches = []
for b in plan.get('branches', []):
    found = [x for x in get(f"{api}/git/matching-refs/heads/{b['name']}") if x['ref'] == 'refs/heads/' + b['name']]
    if not found: say(f"{b['name']}: 이미 없음"); continue
    if found[0]['object']['sha'] != b['sha']: wrong.append(f"{b['name']}: 목록을 만든 뒤 새 커밋이 생김"); continue
    branches.append(b['name'])
for name in plan.get('keepBranches', []):
    if not any(x['ref'] == 'refs/heads/' + name for x in get(f'{api}/git/matching-refs/heads/{name}')): wrong.append(f'{name}: 남겨야 할 브랜치가 없음')
if wrong:
    say('멈춤. 아무것도 지우지 않았습니다.')
    for w in wrong: say(w)
    finish(1)

verb = '삭제' if delete else '삭제 예정'
for want, r, have, old in jobs:
    tag = want['tag']
    if want.get('whole'):
        if delete: gh('api', '-X', 'DELETE', f"{api}/releases/{r['id']}")
        say(f'{verb}: 릴리스 {tag} 전체 ({len(old)}개 파일)'); continue
    for a in old:
        if delete: gh('api', '-X', 'DELETE', f"{api}/releases/assets/{a['id']}")
        say(f"{verb}: {tag}/{a['name']} ({a['size']/1e6:.0f}MB)")
    # the checksum list must not name files that are gone
    gone = {a['name'] for a in want['delete']}
    sums = gh('api', '-H', 'Accept: application/octet-stream', f"{api}/releases/assets/{have['SHA256SUMS.txt']['id']}").decode().splitlines()
    left = [l for l in sums if l.strip() and l.split()[-1] not in gone]
    if len(left) != len([l for l in sums if l.strip()]):
        if delete:
            with tempfile.TemporaryDirectory() as d:
                f = Path(d) / 'SHA256SUMS.txt'; f.write_text('\n'.join(left) + '\n'); gh('release', 'upload', tag, str(f), '--clobber', '--repo', repo)
        say(f'{tag}/SHA256SUMS.txt: 지운 파일의 줄을 뺌 ({len(left)}줄 남음)')
    body, text = r['body'] or '', want.get('replaceText')
    if text and text[0] in body:
        if delete:
            with tempfile.TemporaryDirectory() as d:
                f = Path(d) / 'notes.md'; f.write_text(body.replace(text[0], text[1], 1)); gh('release', 'edit', tag, '--notes-file', str(f), '--repo', repo)
        say(f'{tag}: 옛 파일을 가리키던 안내 문장을 바꿈')
for name in branches:
    if delete: gh('api', '-X', 'DELETE', f'{api}/git/refs/heads/{name}')
    say(f'{verb}: 브랜치 {name}')
say(f"{'지운' if delete else '지울'} 릴리스 파일 용량: {freed/1e9:.2f}GB" + ('' if delete else '. 미리 보기라서 아무것도 지우지 않았습니다.'))
finish()

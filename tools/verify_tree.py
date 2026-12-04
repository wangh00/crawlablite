"""Compare two explicitly supplied, stopped filesystem trees without modifying either."""
import hashlib
import os
import stat
import sys
from pathlib import Path

def manifest(root):
    root=Path(root);out={}
    for path in sorted(root.rglob('*')):
        s=path.lstat();name=path.relative_to(root).as_posix()
        item=[stat.S_IFMT(s.st_mode),stat.S_IMODE(s.st_mode),s.st_uid,s.st_gid]
        if path.is_symlink():item+=['link',os.readlink(path)]
        elif path.is_file():
            digest=hashlib.sha256()
            with path.open('rb') as f:
                for block in iter(lambda:f.read(1024*1024),b''):digest.update(block)
            item+=[s.st_size,digest.hexdigest()]
        out[name]=item
    return out

if __name__=='__main__':
    a,b=manifest(sys.argv[1]),manifest(sys.argv[2])
    mismatch=[name for name in sorted(a.keys()|b.keys()) if a.get(name)!=b.get(name)]
    if mismatch:raise SystemExit('Tree mismatch: '+repr(mismatch[:10]))
    print('PASS: %d paths match contents/ownership/mode'%len(a))

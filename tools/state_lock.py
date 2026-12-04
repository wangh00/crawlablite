"""Prevent two containers from sharing one node's identity directory (Linux runtime)."""
import fcntl
import os
import sys
from pathlib import Path

def main():
    home=Path(os.environ.get('CRAWLABLITE_STATE_LOCK_DIR','/root/.crawlablite'));home.mkdir(parents=True,exist_ok=True)
    fd=os.open(home/'.runtime.lock',os.O_CREAT|os.O_RDWR,0o600)
    try:
        fcntl.flock(fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
    except BlockingIOError:
        os.close(fd)
        raise SystemExit('This node metadata directory is already in use; each Worker needs an independent directory.')
    os.set_inheritable(fd,True)
    os.execvp(sys.argv[1],sys.argv[1:])

if __name__=='__main__':main()

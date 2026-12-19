#!/usr/bin/env python3
import hashlib, sys

def hash_stream(f, name):
    h = hashlib.sha256()
    while True:
        chunk = f.read(65536)
        if not chunk:
            break
        h.update(chunk)
    print(f"{h.hexdigest()}  {name}")

args = sys.argv[1:]
if not args:
    hash_stream(sys.stdin.buffer, "-")
else:
    for p in args:
        if p == "-":
            hash_stream(sys.stdin.buffer, "-")
        else:
            with open(p, "rb") as f:
                hash_stream(f, p)

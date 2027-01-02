#!/usr/bin/env python3

import os
import json

VERSION = os.getenv("VERSION")
TIMESTAMP = os.getenv("TIMESTAMP")
CHANGELOG = os.getenv("CHANGELOG")
IS_RELEASE = os.getenv("IS_RELEASE")
IS_PRE_RELEASE = os.getenv("IS_PRERELEASE")

RELEASE = {}
PRE = {}
NIGHTLY = {}
if IS_RELEASE == "true":
    RELEASE = {
        "version": VERSION,
        "timestamp": TIMESTAMP,
        "note": CHANGELOG,
    }
elif IS_PRE_RELEASE == "true":
    PRE = {
        "version": VERSION,
        "timestamp": TIMESTAMP,
        "note": CHANGELOG,
    }
else:
    NIGHTLY = {
        "version": VERSION,
        "timestamp": TIMESTAMP,
    }

payload = json.dumps(
    {"pre": PRE, "release": RELEASE, "nightly": NIGHTLY},
    ensure_ascii=False,
)

with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as f:
    f.write(f"payload={payload}\n")

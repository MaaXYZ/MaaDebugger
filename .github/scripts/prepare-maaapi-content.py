#!/usr/bin/env python3

import os
import json
import subprocess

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

subprocess.run(
    "echo",
    f"payload={json.dumps(
        {"pre": PRE, "release": RELEASE, "nightly": NIGHTLY},
        ensure_ascii=False,
        encoding="utf-8",
    )}",
    '>> "$GITHUB_OUTPUT"',
    shell=True,
)

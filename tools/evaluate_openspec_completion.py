#!/usr/bin/env python3
"""Evaluate one annotated OpenSpec apply outcome read as JSON from stdin."""

import json
import sys


def evaluate(record):
    if not isinstance(record, dict):
        raise ValueError("record must be an object")
    apply = record.get("apply")
    if not isinstance(apply, dict) or apply.get("taskTrackingConfigured") is not True:
        raise ValueError("apply must contain tracked task progress")
    state = apply.get("state")
    if state not in ("ready", "blocked", "all_done"):
        raise ValueError("unknown apply state")
    progress = apply.get("progress")
    if not isinstance(progress, dict):
        raise ValueError("missing progress")
    total, complete, remaining = (progress.get(k) for k in ("total", "complete", "remaining"))
    if any(type(n) is not int or n < 0 for n in (total, complete, remaining)):
        raise ValueError("progress counts must be nonnegative integers")
    if complete + remaining != total or (
        state == "all_done" and remaining != 0
    ) or (state == "ready" and remaining == 0):
        raise ValueError("inconsistent progress and state")

    outcome = record.get("outcome")
    if outcome == "completed":
        if state != "all_done":
            raise ValueError("completed outcome requires all_done")
        return "completed with all tracked tasks done"
    if outcome == "paused":
        reason = record.get("stopReason")
        if not isinstance(reason, dict) or reason.get("kind") not in (
            "blocker", "clarification", "error", "user_interrupt"
        ) or not isinstance(reason.get("detail"), str) or not reason["detail"].strip():
            raise ValueError("paused outcome requires stopReason with an allowed kind and concrete detail")
        return "pause has a stated reason; verify its factual basis separately"
    raise ValueError("outcome must be completed or paused")


def main():
    try:
        result = evaluate(json.load(sys.stdin))
    except (ValueError, TypeError) as error:
        print(f"FAIL: {error}", file=sys.stderr)
        return 1
    print(f"PASS: {result}")
    return 0


if __name__ == "__main__":
    sys.exit(main())

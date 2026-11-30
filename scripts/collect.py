#!/usr/bin/env python3
"""Collects benchmark results from GitHub Actions runs.

    scripts/collect.py RUN_ID [RUN_ID ...] > results.jsonl

Prints one JSON object per job: the BENCH_RESULT line the job logged, plus
the job's queue and wall-clock times from the GitHub API.
"""
import datetime
import json
import subprocess
import sys


def gh(*args):
    return subprocess.run(["gh", *args], check=True, capture_output=True, text=True).stdout


def ts(s):
    return datetime.datetime.fromisoformat(s.replace("Z", "+00:00")) if s else None


def main(run_ids):
    repo = json.loads(gh("repo", "view", "--json", "nameWithOwner"))["nameWithOwner"]
    for run_id in run_ids:
        jobs = json.loads(gh("api", f"repos/{repo}/actions/runs/{run_id}/jobs?per_page=100"))["jobs"]
        for job in jobs:
            if job.get("conclusion") == "skipped":
                continue
            log = subprocess.run(["gh", "run", "view", "-R", repo, "--job", str(job["id"]), "--log"],
                                 capture_output=True, text=True).stdout
            result = {}
            for line in log.splitlines():
                i = line.find("BENCH_RESULT ")
                if i >= 0 and line[i + 13:].startswith("{"):
                    result = json.loads(line[i + 13:])
            created, started, done = ts(job.get("created_at")), ts(job.get("started_at")), ts(job.get("completed_at"))
            result.update({
                "run_id": run_id,
                "job": job["name"],
                "conclusion": job.get("conclusion"),
                "runner_labels": job.get("labels"),
                "queue_seconds": (started - created).total_seconds() if created and started else None,
                "job_wall_seconds": (done - started).total_seconds() if started and done else None,
            })
            print(json.dumps(result))


if __name__ == "__main__":
    if len(sys.argv) < 2:
        sys.exit(__doc__)
    main(sys.argv[1:])

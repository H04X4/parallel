#!/usr/bin/env python3
"""Local X5 contest receipt for Codex rollout usage."""
import argparse
import datetime as dt
import html
from http.server import BaseHTTPRequestHandler, HTTPServer
import json
import os
from pathlib import Path
import sys
import uuid
from zoneinfo import ZoneInfo

MOSCOW = ZoneInfo("Europe/Moscow")
START = dt.datetime.fromisoformat("2026-11-23T10:45:25+00:00")
END = dt.datetime(2026, 12, 8, tzinfo=MOSCOW)
FIELDS = ("input_tokens", "cached_input_tokens", "output_tokens")
CONFIG = Path(os.environ.get("XDG_CONFIG_HOME", Path.home() / ".config")) / "x5-codex-widget.json"


def usage(data):
    if not isinstance(data, dict):
        raise ValueError("missing usage")
    values = tuple(data.get(field) for field in FIELDS)
    if any(type(value) is not int or value < 0 for value in values):
        raise ValueError("invalid usage")
    input_tokens, cached, output = values
    if cached > input_tokens or data.get("total_tokens") != input_tokens + output:
        raise ValueError("inconsistent usage")
    return values


def timestamp(record):
    result = dt.datetime.fromisoformat(record["timestamp"].replace("Z", "+00:00"))
    if result.tzinfo is None:
        raise ValueError("timestamp without timezone")
    return result


def entries(path, thread, project):
    previous = (0, 0, 0)
    records = []
    skipped = 0
    cwd = project
    with path.open(encoding="utf-8") as source:
        meta = json.loads(source.readline())
        payload = meta.get("payload", {})
        if (
            meta.get("type") != "session_meta"
            or payload.get("id") != thread
            or payload.get("model_provider") != "openai"
            or payload.get("forked_from_id")
            or not payload.get("cwd")
            or Path(payload["cwd"]).resolve() != project
        ):
            raise ValueError("session source or project cannot be verified")
        for number, line in enumerate(source, 2):
            if not line.endswith("\n"):
                break
            if '"token_count"' not in line and '"turn_context"' not in line:
                continue
            event = json.loads(line)
            payload = event.get("payload", {})
            if event.get("type") == "turn_context":
                directory = payload.get("cwd")
                cwd = Path(directory).resolve() if directory else None
                continue
            if event.get("type") != "event_msg" or payload.get("type") != "token_count":
                continue
            info = payload.get("info")
            if info is None:
                continue
            try:
                total = usage(info["total_token_usage"])
            except (ValueError, KeyError, TypeError):
                skipped += 1
                previous = None
                continue
            if previous == total:
                continue
            delta = None if previous is None else tuple(a - b for a, b in zip(total, previous))
            if delta is not None and any(value < 0 for value in delta):
                # A reset or out-of-order record makes subsequent attribution ambiguous.
                return [], skipped + 1
            previous = total
            try:
                when = timestamp(event)
                last = usage(info["last_token_usage"])
                if delta != last:
                    raise ValueError("increment does not match the latest request")
            except (ValueError, KeyError, TypeError, AttributeError):
                skipped += 1
                continue
            if cwd != project or not START <= when < END:
                continue
            input_tokens, cached, output = delta
            records.append(dict(thread=thread, line=number, timestamp=when.isoformat(),
                                input_tokens=input_tokens, cache_read_tokens=cached,
                                output_tokens=output, counted_tokens=input_tokens-cached+output))
    return records, skipped


def collect(project, threads, codex_home, day, title=None):
    project = project.resolve()
    files = {}
    for folder in ("sessions", "archived_sessions"):
        for path in (codex_home / folder).rglob("rollout-*.jsonl"):
            if path.name[-42:-6] in threads:
                files.setdefault(path.name[-42:-6], []).append(path)
    evidence = []
    excluded = 0
    unavailable = []
    for thread in sorted(threads):
        paths = files.get(thread, [])
        try:
            if len(paths) != 1:
                raise ValueError("missing or duplicate rollout")
            records, skipped = entries(paths[0], thread, project)
            excluded += skipped
            evidence.extend(record for record in records
                            if day is None or dt.datetime.fromisoformat(record["timestamp"]).astimezone().date() == day)
        except (OSError, ValueError, TypeError):
            unavailable.append(thread)
    evidence.sort(key=lambda record: (dt.datetime.fromisoformat(record["timestamp"]), record["thread"], record["line"]))
    totals = {key: sum(record[key] for record in evidence)
              for key in ("input_tokens", "cache_read_tokens", "output_tokens", "counted_tokens")}
    return dict(project=title or project.name, report_date=day.isoformat() if day else None, **totals,
                packs=totals["counted_tokens"]//1000,
                remainder_tokens=totals["counted_tokens"]%1000, recorded_requests=len(evidence),
                skipped_records=excluded, unavailable_sessions=unavailable,
                allowed_sessions=sorted(threads), evidence=evidence)


def display(value):
    return f"{value:,}".replace(",", "\u202f")


def render(report):
    value = report
    return f"""<!doctype html><html lang="ru"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta http-equiv="refresh" content="10"><title>X5 × Codex · PARALLEL</title>
<style>
*{{box-sizing:border-box}}body{{margin:0;padding:24px;min-height:100vh;display:grid;place-items:center;background:#edf2e9;color:#10251a;font:16px system-ui}}
main{{width:min(100%,720px);padding:clamp(24px,6vw,48px);background:#fff;border-radius:24px;border:1px solid #d9e4d8}}
header{{display:flex;justify-content:space-between;gap:14px;flex-wrap:wrap;font-weight:700}}
h1{{font-size:clamp(28px,6vw,48px);line-height:1.04;margin:30px 0 10px}}
strong{{font-size:clamp(56px,13vw,106px);color:#106435;line-height:1}}
dl{{display:grid;grid-template-columns:1fr auto;gap:12px;border-top:1px solid #d9e4d8;padding-top:18px}}dd{{margin:0;font-variant-numeric:tabular-nums}}
p,dt{{color:#45574b}}a{{color:#105f34}}small{{color:#45574b}}span{{font-variant-numeric:tabular-nums}}
</style><main><header><span>X5 Клуб × Codex</span><span>{html.escape(value["project"])}</span></header>
<h1>Конкурсный чек</h1><strong>{display(value["packs"])}</strong> <b>пачек гречки</b>
<p>{html.escape(value["report_date"] or "За период конкурса")} · 1 пачка = 1 000 токенов</p>
<dl><dt>Учтено токенов</dt><dd><b>{display(value["counted_tokens"])}</b></dd>
<dt>Входные до вычета кэша</dt><dd>{display(value["input_tokens"])}</dd>
<dt>Чтение кэша</dt><dd>−{display(value["cache_read_tokens"])}</dd>
<dt>Выходные</dt><dd>+{display(value["output_tokens"])}</dd>
<dt>Остаток до пересчёта в целые пачки</dt><dd>{display(value["remainder_tokens"])}</dd></dl>
<p>{value["recorded_requests"]} запросов учтено · {value["skipped_records"]} записей пропущено · {len(value["unavailable_sessions"])} сессий не подтверждено</p>
<small>Период приёма работ по Москве · 23 ноября – 7 декабря 2026. Локальные журналы Codex. Расход подтверждает организатор.</small>
<p><a href="/evidence.json">Скачать данные для сверки</a></p></main></html>"""


def serve(report, port):
    class Widget(BaseHTTPRequestHandler):
        def do_GET(self):
            if self.headers.get("Host") != f"127.0.0.1:{port}":
                self.send_error(400)
                return
            if self.path not in ("/", "/evidence.json"):
                self.send_error(404)
                return
            is_json = self.path == "/evidence.json"
            values = report()
            value = json.dumps(values, ensure_ascii=False, indent=2) if is_json else render(values)
            body = value.encode()
            self.send_response(200)
            self.send_header("Content-Type", ("application/json" if is_json else "text/html") + "; charset=utf-8")
            self.send_header("Cache-Control", "no-store")
            self.send_header("X-Content-Type-Options", "nosniff")
            if is_json:
                self.send_header("Content-Disposition", 'attachment; filename="parallel-codex-usage.json"')
            self.end_headers()
            self.wfile.write(body)

    with HTTPServer(("127.0.0.1", port), Widget) as server:
        print(f"http://127.0.0.1:{port}/", flush=True)
        server.serve_forever()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--config", type=Path, default=CONFIG)
    parser.add_argument("--codex-home", type=Path,
                        default=Path(os.environ.get("CODEX_HOME", Path.home()/".codex")))
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--json", action="store_true")
    mode.add_argument("--serve", type=int, metavar="PORT")
    dates = parser.add_mutually_exclusive_group()
    dates.add_argument("--day", type=dt.date.fromisoformat)
    dates.add_argument("--today", action="store_true")
    args = parser.parse_args()
    try:
        config = json.loads(args.config.read_text())
        project = Path(config["project"]).resolve(strict=True)
        threads = {str(uuid.UUID(value)) for value in config["sessions"]}
        if not project.is_dir() or not threads:
            raise ValueError("project and at least one session are required")

        title = config.get("title", project.name)
        if not isinstance(title, str) or not title.strip():
            raise ValueError("project title must be text")

        def report():
            day = dt.datetime.now().astimezone().date() if args.today else args.day
            return collect(project, threads, args.codex_home, day, title)

        if args.serve:
            serve(report, args.serve)
            return
        value = report()
        if args.json:
            print(json.dumps(value, indent=2, ensure_ascii=False))
        else:
            print(f'X5 × Codex · {value["project"]} · {value["report_date"] or "конкурс"}')
            print(f'{display(value["counted_tokens"])} токенов · {display(value["packs"])} пачек гречки')
            print(f'{display(value["input_tokens"])} входных − {display(value["cache_read_tokens"])} чтение кэша '
                  f'+ {display(value["output_tokens"])} выходных')
            print(f'{value["recorded_requests"]} запросов · {value["skipped_records"]} пропущено · '
                  f'{len(value["unavailable_sessions"])} сессий не подтверждено')
    except (OSError, ValueError, TypeError, KeyError) as err:
        parser.exit(2, f"x5-codex-widget: {err}\n")


if __name__ == "__main__":
    main()

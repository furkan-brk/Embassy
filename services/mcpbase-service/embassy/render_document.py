# Runs inside the sandbox (no network, no credentials, read-only disk) and
# writes the report document from the checked draft. `input` is the draft and
# `vars` holds its format; the draft is only ever parsed as data.
import csv
import io
import json


def unique(pairs):
    out = {}
    for key, value in pairs:
        if key in out:
            raise ValueError("duplicate field")
        out[key] = value
    return out


def refuse(_):
    raise ValueError("not a JSON number")


def render(text, kind, delimiter):
    if kind == "json":
        doc = json.loads(text, object_pairs_hook=unique, parse_constant=refuse)
        return json.dumps(doc, ensure_ascii=False, allow_nan=False)
    if kind == "csv":
        table = list(csv.reader(io.StringIO(text, newline=""), delimiter=delimiter, strict=True))
        out = io.StringIO(newline="")
        csv.writer(out, delimiter=delimiter, lineterminator="\n").writerows(row for row in table if row)
        return out.getvalue().rstrip("\n")
    if kind == "text":
        return text
    raise ValueError("unknown format")


result = render(input, vars["format"], vars.get("delimiter") or ",")

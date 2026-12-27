// The Python script that runs a Langflow component inside the sandbox.

package foreignrunner

// langflowBootstrap is passed as `python -I -c <langflowBootstrap>` inside the
// lfx image. Like pythonBootstrap it is OURS and fixed: the component's code
// arrives on stdin as data and is only ever evaluated by lfx inside the sandbox.
//
// Protocol: ONE line of JSON on stdin —
//
//	{"code": <Langflow component source>, "inputs": {field: text},
//	 "secrets": {field: text}, "output": <output name>}
//
// and ONE line on stdout — {"output": text, "stdout_tail": "…", "error": "…"}.
//
// It runs the component the way Langflow does, minus the graph: evaluate the
// source into its Component class, `set` the field values, `run`, and read the
// chosen output. Going through lfx's own Component API (not a one-node flow)
// means the component does not depend on how complete its export was, and lfx's
// own handling applies: inputs are validated, and a secret that shows up in a
// result is replaced by "**********".
//
// Legend gives text; the declared input says what the component wants, so each
// value is converted: Data/DataFrame inputs get a one-row object holding the
// text, numbers and booleans are parsed, Message inputs get a Message.
const langflowBootstrap = `import sys, json, io, contextlib, asyncio, traceback


def _input_decl(inst, name):
    for inp in getattr(inst, "inputs", None) or []:
        if getattr(inp, "name", None) == name:
            return inp
    return None


def _coerce(inst, name, value):
    decl = _input_decl(inst, name)
    if decl is None:
        return value
    kind = type(decl).__name__
    types = set(getattr(decl, "input_types", None) or [])
    if kind == "DataInput" or (("Data" in types or "JSON" in types) and not types & {"Message", "Text"}):
        from lfx.schema.data import Data
        return Data(data={"text": value})
    if kind == "DataFrameInput" or "DataFrame" in types:
        from lfx.schema.dataframe import DataFrame
        return DataFrame([{"text": value}])
    if kind in ("IntInput", "SliderInput") and isinstance(value, str):
        return int(float(value))
    if kind == "FloatInput" and isinstance(value, str):
        return float(value)
    if kind == "BoolInput" and isinstance(value, str):
        return value.strip().lower() in ("1", "true", "yes", "on")
    if kind == "MessageInput":
        from lfx.schema.message import Message
        return Message(text=value)
    return value


def _to_text(r):
    if r is None:
        return ""
    if isinstance(r, str):
        return r
    text = getattr(r, "text", None)
    if isinstance(text, str):
        return text
    data = getattr(r, "data", None)
    if isinstance(data, dict):
        t = data.get(getattr(r, "text_key", "text"))
        return t if isinstance(t, str) else json.dumps(data, ensure_ascii=False, default=str)
    for dump in ("model_dump", "dict"):
        f = getattr(r, dump, None)
        if callable(f):
            try:
                return json.dumps(f(), ensure_ascii=False, default=str)
            except Exception:
                pass
    return json.dumps(r, ensure_ascii=False, default=str)


async def _run(req):
    from lfx.custom.eval import eval_custom_component_code

    cls = eval_custom_component_code(req["code"])
    inst = cls(_code=req["code"])
    # An export carries helper entries next to the real fields (code, tool
    # metadata…); only what the component declares is set. A component with no
    # declared inputs takes everything.
    declared = {getattr(i, "name", None) for i in (getattr(inst, "inputs", None) or [])}
    values = {}
    for k, v in (req.get("inputs") or {}).items():
        if not declared or k in declared:
            values[k] = _coerce(inst, k, v)
    for k, v in (req.get("secrets") or {}).items():
        if not declared or k in declared:
            values[k] = v
    inst.set(**values)
    results, _ = await inst.run()
    if not isinstance(results, dict) or not results:
        return ""
    want = req.get("output") or ""
    return _to_text(results[want] if want in results else next(iter(results.values())))


def main():
    req = json.loads(sys.stdin.readline())
    out = io.StringIO()
    err, text = "", ""
    try:
        with contextlib.redirect_stdout(out):
            text = asyncio.run(_run(req))
    except BaseException as e:
        err = "".join(traceback.format_exception_only(type(e), e)).strip()[-2000:]
    sys.stdout.write(json.dumps({"output": text, "stdout_tail": out.getvalue()[-4096:], "error": err}, ensure_ascii=False) + "\n")
    sys.stdout.flush()


main()
`

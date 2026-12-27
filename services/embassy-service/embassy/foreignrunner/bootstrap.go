// The Python script that starts user code inside the sandbox.

package foreignrunner

// bootstrap.go holds the two constants that decide what actually runs inside a
// Python sandbox: the image and the script that wraps the user's code. Both are
// OURS and fixed. The user's code never reaches argv or an image — it arrives
// on stdin as data and is exec'd by the script inside the sandbox.

// pythonImage is the stock interpreter image, pinned to the OCI index digest so
// a moved tag cannot swap the runtime under us (the same rule stdiorunner
// applies to its runtimes). Refresh deliberately: re-resolve the digest with
// `docker buildx imagetools inspect python:3.13-alpine` and update it in a
// reviewed change. It must stay a stock image: the runner pulls by digest from
// a registry, and there is no registry for a custom one yet.
const pythonImage = "python:3.13-alpine@sha256:8bcfa47b04b853a17aaf909362b847b2112fd6ec4105ea553ef9a43bafbb5916"

// pythonBootstrap is passed as `python -I -S -c <pythonBootstrap>`.
//
// Protocol: ONE line of JSON on stdin — {"code", "input", "vars"} — and ONE
// line of JSON on stdout — {"output", "stdout_tail", "error"}. The code sees
// `input` (the node's text input), `vars` (earlier node outputs, str→str) and
// assigns `result`. A non-string result is JSON-encoded. print() output is
// captured into stdout_tail; an exception comes back as `error` with a
// traceback that omits this wrapper, because the sandbox discards stderr.
//
// The result is wholly chosen by the user's own code, so there is nothing to
// protect in the framing: code that writes its own line first only changes its
// own node's output.
const pythonBootstrap = `import sys, json, io, contextlib, traceback

def main():
    req = json.loads(sys.stdin.readline())
    out = io.StringIO()
    env = {"__name__": "__main__", "input": req.get("input", ""), "vars": req.get("vars") or {}, "result": None}
    err = ""
    try:
        with contextlib.redirect_stdout(out):
            exec(compile(req["code"], "<node>", "exec"), env)
    except BaseException as e:
        tb = e.__traceback__.tb_next if e.__traceback__ else None
        err = "".join(traceback.format_exception(type(e), e, tb))[-2000:]
    res = env.get("result")
    if res is None:
        res = ""
    elif not isinstance(res, str):
        try:
            res = json.dumps(res, ensure_ascii=False, default=str)
        except Exception:
            res = str(res)
    sys.stdout.write(json.dumps({"output": res, "stdout_tail": out.getvalue()[-4096:], "error": err}, ensure_ascii=False) + "\n")
    sys.stdout.flush()

main()
`

package foreignrunner

// Real containers, the real Langflow executor. Gated like integration_test.go and
// by the image to use:
//
//	dev/build-lfx-runner.sh
//	DOCKER_INTEGRATION=1 FOREIGN_LANGFLOW_IMAGE=agenttale/lfx-runner:dev \
//	  go test ./embassy/foreignrunner/ -run LangflowIntegration -v

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/embassy-service/embassy/sandbox"
)

// mergerCode is a hand-written Langflow component of the kind users paste into a
// "Custom Component" node: pure logic, importing only from langflow.
const mergerCode = `from langflow.custom import Component
from langflow.io import MessageTextInput, Output
from langflow.schema.message import Message

class ContextMerger(Component):
    display_name = "Python Context Merger"
    description = "RAG ve Web kaynaklarını birleştirir."

    inputs = [
        MessageTextInput(name="rag_context", display_name="RAG Context"),
        MessageTextInput(name="web_context", display_name="Web Context"),
    ]
    outputs = [
        Output(display_name="Combined Context", name="combined_output", method="merge_contexts"),
    ]

    def merge_contexts(self) -> Message:
        rag = self.rag_context or "Doküman verisi bulunamadı."
        web = (self.web_context or "Web verisi bulunamadı.")[:2000]
        combined = f"### DOKÜMAN (RAG) VERİSİ:\n{rag}\n\n### CANLI WEB VERİSİ:\n{web}"
        return Message(text=combined)
`

const typedCode = `from langflow.custom import Component
from langflow.io import DataInput, SecretStrInput, MessageTextInput, IntInput, BoolInput, Output
from langflow.schema import Data

class Typed(Component):
    inputs = [
        DataInput(name="d", display_name="D"),
        SecretStrInput(name="api_key", display_name="Key"),
        IntInput(name="n", display_name="N", value=3),
        BoolInput(name="flag", display_name="Flag", value=False),
        MessageTextInput(name="m", display_name="M"),
    ]
    outputs = [Output(name="o", display_name="O", method="go")]

    def go(self) -> Data:
        return Data(data={"text": f"d={self.d.text}|key={self.api_key}|n={self.n + 1}|flag={self.flag}|m={self.m}"})
`

const netCode = `from langflow.custom import Component
from langflow.io import Output
from langflow.schema.message import Message
import socket

class Net(Component):
    inputs = []
    outputs = [Output(name="o", display_name="O", method="go")]

    def go(self) -> Message:
        out = []
        for host in ("1.1.1.1", "169.254.169.254"):
            try:
                socket.create_connection((host, 80), 3)
                out.append(host + ":REACHED")
            except OSError:
                out.append(host + ":blocked")
        return Message(text=",".join(out))
`

func langflowIntegrationRunner(t *testing.T) *Runner {
	t.Helper()
	if os.Getenv("DOCKER_INTEGRATION") != "1" {
		t.Skip("set DOCKER_INTEGRATION=1 to run real Docker integration tests")
	}
	image := os.Getenv("FOREIGN_LANGFLOW_IMAGE")
	if image == "" {
		t.Skip("set FOREIGN_LANGFLOW_IMAGE (see dev/build-lfx-runner.sh) to test the langflow runtime")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	opts := Options{LangflowImage: image}
	if probe, err := sandbox.NewDocker(os.Getenv("DOCKER_HOST")); err == nil {
		probe.Negotiate(ctx)
		if ok, err := probe.HasRuntime(ctx, "runsc"); err == nil && ok {
			opts.Runtime = "runsc"
		} else {
			t.Log("gVisor (runsc) is not registered here: running on the engine default runtime")
		}
	}
	r, err := New(ctx, os.Getenv("DOCKER_HOST"), opts)
	if err != nil {
		t.Skipf("Docker daemon unreachable: %v", err)
	}
	t.Cleanup(r.Shutdown)
	return r
}

func langflowRun(t *testing.T, r *Runner, req RunRequest) *RunResult {
	t.Helper()
	req.Runtime, req.Wallet = RuntimeLangflow, "0xintegration"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	start := time.Now()
	res, err := r.Run(ctx, req)
	if err != nil {
		t.Fatalf("runner error: %v", err)
	}
	t.Logf("%s in %s", req.Output, time.Since(start).Round(100*time.Millisecond))
	return res
}

func TestLangflowIntegration_ContextMerger(t *testing.T) {
	r := langflowIntegrationRunner(t)
	res := langflowRun(t, r, RunRequest{Code: mergerCode, Output: "combined_output",
		Inputs: map[string]string{"rag_context": "R-from-docs", "web_context": "W-from-web"}})
	want := "### DOKÜMAN (RAG) VERİSİ:\nR-from-docs\n\n### CANLI WEB VERİSİ:\nW-from-web"
	if res.Error != "" || res.Output != want {
		t.Fatalf("res = %+v\nwant %q", res, want)
	}

	// An unconnected input keeps the component's own fallback.
	res = langflowRun(t, r, RunRequest{Code: mergerCode, Output: "combined_output", Inputs: map[string]string{"rag_context": "only rag"}})
	if res.Error != "" || !strings.Contains(res.Output, "Web verisi bulunamadı.") {
		t.Fatalf("res = %+v", res)
	}
}

func TestLangflowIntegration_TextIsConvertedToTheDeclaredInputTypes(t *testing.T) {
	r := langflowIntegrationRunner(t)
	res := langflowRun(t, r, RunRequest{Code: typedCode, Output: "o",
		Inputs:  map[string]string{"d": "doc text", "n": "41", "flag": "true", "m": "hello"},
		Secrets: map[string]string{"api_key": "sk-integration-secret"}})
	// lfx scrubs a secret that shows up in a result: the component received it
	// (it ran), and it cannot leave through the output.
	want := "d=doc text|key=**********|n=42|flag=True|m=hello"
	if res.Error != "" || res.Output != want {
		t.Fatalf("res = %+v\nwant %q", res, want)
	}
	if strings.Contains(res.Output, "sk-integration-secret") {
		t.Fatal("the secret came back out")
	}
}

func TestLangflowIntegration_HasNoNetwork(t *testing.T) {
	r := langflowIntegrationRunner(t)
	res := langflowRun(t, r, RunRequest{Code: netCode, Output: "o"})
	if res.Error != "" || res.Output != "1.1.1.1:blocked,169.254.169.254:blocked" {
		t.Fatalf("the sandbox reached the network: %+v", res)
	}
}

func TestLangflowIntegration_FailuresAreReadable(t *testing.T) {
	r := langflowIntegrationRunner(t)

	boom := strings.Replace(netCode, `            try:
                socket.create_connection((host, 80), 3)
                out.append(host + ":REACHED")
            except OSError:
                out.append(host + ":blocked")`, `            raise ValueError("nope")`, 1)
	if res := langflowRun(t, r, RunRequest{Code: boom, Output: "o"}); !strings.Contains(res.Error, "ValueError: nope") {
		t.Errorf("a failing component: %+v", res)
	}

	missing := strings.Replace(netCode, "import socket", "import some_package_that_is_not_installed", 1)
	if res := langflowRun(t, r, RunRequest{Code: missing, Output: "o"}); !strings.Contains(res.Error, "some_package_that_is_not_installed") {
		t.Errorf("a missing package should be named: %+v", res)
	}

	if res := langflowRun(t, r, RunRequest{Code: "this is not python (", Output: "o"}); res.Error == "" {
		t.Errorf("invalid source must be an error: %+v", res)
	}
}

func TestLangflowIntegration_TimeoutAndCleanup(t *testing.T) {
	r := langflowIntegrationRunner(t)
	loop := strings.Replace(netCode, `            raise ValueError("nope")`, "", 1)
	loop = strings.Replace(loop, "        out = []", "        while True:\n            pass\n        out = []", 1)
	res := langflowRun(t, r, RunRequest{Code: loop, Output: "o", TimeoutMS: 15000})
	if !strings.Contains(res.Error, "timed out") {
		t.Fatalf("res = %+v", res)
	}
	// Nothing left behind.
	deadline := time.Now().Add(10 * time.Second)
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		ids, err := r.docker.ListByLabel(ctx, LabelSandbox)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		if len(ids) == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("sandboxes leaked: %v", ids)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

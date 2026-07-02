package mcpbase

import "testing"

func TestMergeEndpointsNWay(t *testing.T) {
	t.Parallel()

	input := `{"projects":[
		{"name":"A","base_url":"http://a","endpoints":[
			{"method":"get","path":"/v1/Users","auth":"bearer"},
			{"method":"POST","path":"/v1/users","auth":"bearer"},
			{"method":"GET","path":"/v1/users","auth":""}
		]},
		{"name":"B","base_url":"http://b","endpoints":[
			{"method":"GET","path":"/v1/users"},
			{"method":"DELETE","path":"/v1/users/{id}"}
		]},
		{"name":"C","base_url":"http://c","endpoints":[
			{"method":"GET","path":"/v1/users"},
			{"method":"GET","path":"/v1/orders"}
		]}
	]}`

	merged, err := mergeEndpoints(input)
	if err != nil {
		t.Fatalf("mergeEndpoints: %v", err)
	}

	byKey := map[string]MergedEndpoint{}
	for _, m := range merged {
		byKey[m.Method+" "+m.Path] = m
	}

	if len(merged) != 4 {
		t.Fatalf("merged count = %d, want 4 (%v)", len(merged), merged)
	}

	users := byKey["GET /v1/users"]
	if len(users.Sources) != 3 || users.Sources[0] != "A" || users.Sources[1] != "B" || users.Sources[2] != "C" {
		t.Errorf("GET /v1/users sources = %v, want [A B C]", users.Sources)
	}
	if post := byKey["POST /v1/users"]; len(post.Sources) != 1 || post.Sources[0] != "A" {
		t.Errorf("POST /v1/users sources = %v, want [A]", post.Sources)
	}
	if del := byKey["DELETE /v1/users/{id}"]; len(del.Sources) != 1 || del.Sources[0] != "B" {
		t.Errorf("DELETE sources = %v, want [B]", del.Sources)
	}
	if orders := byKey["GET /v1/orders"]; len(orders.Sources) != 1 || orders.Sources[0] != "C" {
		t.Errorf("GET /v1/orders sources = %v, want [C]", orders.Sources)
	}

	// The duplicated GET /v1/users inside project A must not double-count A.
	if got := len(users.Sources); got != 3 {
		t.Errorf("duplicate within a project inflated sources: %d", got)
	}
}

func TestMergeEndpointsRejectsSingleProject(t *testing.T) {
	t.Parallel()

	_, err := mergeEndpoints(`{"projects":[{"name":"A","endpoints":[]}]}`)
	if err == nil {
		t.Fatal("expected error for <2 projects")
	}
}

func TestMergeEndpointsInvalidJSON(t *testing.T) {
	t.Parallel()

	if _, err := mergeEndpoints(`not json`); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

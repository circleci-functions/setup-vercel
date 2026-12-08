package main

import (
	"context"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk/sdktest"

	"github.com/circleci-functions/setup-vercel/vercel"
)

func TestSetOutputs(t *testing.T) {
	cases := []struct {
		name string
		d    vercel.Deployment
		want map[string]any
	}{
		{
			name: "single deployment response",
			d:    vercel.Deployment{ID: "dpl_1", URL: "my-app-abc.vercel.app", InspectorURL: "https://vercel.com/acme/my-app/dpl_1"},
			want: map[string]any{"url": "https://my-app-abc.vercel.app", "id": "dpl_1", "inspect-url": "https://vercel.com/acme/my-app/dpl_1"},
		},
		{
			name: "list response without an inspector URL",
			d:    vercel.Deployment{UID: "dpl_2", URL: "https://my-app-def.vercel.app"},
			want: map[string]any{"url": "https://my-app-def.vercel.app", "id": "dpl_2"},
		},
		{
			name: "nothing to set",
			want: map[string]any{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := sdktest.NewServer(t)
			assert.NilError(t, setOutputs(context.Background(), srv.Client(), tc.d))
			assert.Check(t, cmp.DeepEqual(srv.Outputs(), tc.want))
		})
	}
}

func TestSetOutputsAreDeclared(t *testing.T) {
	srv := sdktest.NewServer(t)
	d := vercel.Deployment{ID: "dpl_1", URL: "my-app.vercel.app", InspectorURL: "https://vercel.com/acme/my-app/dpl_1"}
	assert.NilError(t, setOutputs(context.Background(), srv.Client(), d))
	declared := map[string]string{}
	for _, o := range outputs {
		declared[o.Name] = o.Type
	}
	for name, value := range srv.Outputs() {
		assert.Check(t, cmp.Equal(declared[name], "string"), "output %s is not declared as a string", name)
		_, ok := value.(string)
		assert.Check(t, ok, "output %s is not a string", name)
	}
	assert.Check(t, cmp.Len(srv.Outputs(), len(outputs)))
}

func TestOutputsAreValid(t *testing.T) {
	err := functionyaml.Validate(functionyaml.Descriptor{Name: "setup-vercel", Outputs: outputs})
	assert.NilError(t, err)
}

func TestSetOutput_OutputsUnavailable(t *testing.T) {
	srv := sdktest.NewServer(t)
	srv.RefuseOutputs()

	err := setOutput(context.Background(), srv.Client(), outputs[0].Name, "value")
	assert.NilError(t, err)
	assert.Check(t, cmp.Len(srv.Outputs(), 0))
}

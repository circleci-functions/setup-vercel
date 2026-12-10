package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"

	"github.com/circleci-functions/setup-vercel/handoff"
	"github.com/circleci-functions/setup-vercel/vercel"
)

// outputs are the values deploy, wait-for-preview, promote and rollback hand to
// later steps in the job, read with ${{ steps.<id>.outputs.<name> }}.
var outputs = []functionyaml.Output{
	{Name: "url", Type: "string", Description: "https:// URL of the deployment."},
	{Name: "id", Type: "string", Description: "ID of the deployment, dpl_…"},
	{Name: "inspect-url", Type: "string", Description: "Page of the deployment in the Vercel dashboard, when Vercel reports one."},
}

// publish hands the deployment a command worked on to the steps after it, as
// environment variables, an artifact and step outputs.
func publish(ctx context.Context, client *sdk.Client, command string, d vercel.Deployment) error {
	if err := handoff.Publish(ctx, client, command, d, os.Stderr); err != nil {
		return err
	}
	return setOutputs(ctx, client, d)
}

// publishFailure sets the outputs of a deployment that did not succeed, so a
// later step that runs after a failure can still link it, and returns err. A
// failure to set them is reported, but never replaces err.
func publishFailure(ctx context.Context, client *sdk.Client, d vercel.Deployment, err error) error {
	if d.DeploymentID() == "" {
		return err
	}
	if oerr := setOutputs(ctx, client, d); oerr != nil {
		fmt.Fprintf(os.Stderr, "setup-vercel: %v\n", oerr)
	}
	return err
}

// setOutputs sets the outputs that have a value. A run outside a job is not an
// error.
func setOutputs(ctx context.Context, client *sdk.Client, d vercel.Deployment) error {
	for _, o := range []struct{ name, value string }{
		{"url", d.HTTPSURL()},
		{"id", d.DeploymentID()},
		{"inspect-url", d.InspectorURL},
	} {
		if o.value == "" {
			continue
		}
		if err := setOutput(ctx, client, o.name, o.value); err != nil {
			return err
		}
	}
	return nil
}

func setOutput(ctx context.Context, client *sdk.Client, name string, value any) error {
	err := client.SetOutput(ctx, name, value)
	if err != nil && !errors.Is(err, sdk.ErrNoServer) && !errors.Is(err, sdk.ErrOutputsUnavailable) {
		return fmt.Errorf("set output %s: %w", name, err)
	}
	return nil
}

package service

import (
	"fmt"
	"testing"
	"time"

	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/domain"
)

func TestParallelBulkRegistrationKeepsEveryResult(t *testing.T) {
	f := newServiceFixture(t)
	inputs := make([]domain.ToolRevision, 20)
	for index := range inputs {
		inputs[index] = domain.ToolRevision{WorkspaceID: f.workspace.ID, RequesterZoneID: f.origin.ID, VersionTag: fmt.Sprintf("PAR-%02d", index), ProtocolFamily: "tool-use", OperationCount: 1, RequestedUnits: 1, ExpiresAt: f.clock.Now().Add(24 * time.Hour)}
	}
	result, err := f.services.Catalog.BulkRegisterToolRevisions(f.as(f.agent_developer), inputs)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != len(inputs) || result.Succeeded+result.Failed != len(inputs) {
		t.Fatalf("bulk result lost inputs: items=%d succeeded=%d failed=%d", len(result.Items), result.Succeeded, result.Failed)
	}
}

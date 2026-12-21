package resources

import (
	"context"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// FabricSimsResource covers fabric simulation records (addFabricSim,
// getAllFabricSims, getFabricSimByName, delFabricSim, updateFabricSimStatus).
// A simulation is keyed by the name of the fabric it simulates.
type FabricSimsResource struct {
	transport *ones_gfx.Transport
}

// NewFabricSimsResource constructs a FabricSimsResource.
func NewFabricSimsResource(transport *ones_gfx.Transport) *FabricSimsResource {
	return &FabricSimsResource{transport: transport}
}

// FabricSim mirrors Models/Fabricsims.java. FM returns Token as stored.
type FabricSim struct {
	ID           int64              `json:"id,omitempty"`
	FabricName   string             `json:"fabricName,omitempty"`
	SimulationID string             `json:"simulationId,omitempty"`
	Username     string             `json:"username,omitempty"`
	Token        string             `json:"token,omitempty"`
	OrgUUID      string             `json:"orgUuid,omitempty"`
	Status       string             `json:"status,omitempty"`
	UILink       string             `json:"uiLink,omitempty"`
	CreatedAt    ones_gfx.Timestamp `json:"createdAt,omitempty"`
	UpdatedAt    ones_gfx.Timestamp `json:"updatedAt,omitempty"`
}

// AddFabricSimRequest is the body of FabricSimsResource.Add.
type AddFabricSimRequest struct {
	// FabricName is required: it is the key every other simulation call uses.
	FabricName   string  `json:"fabricName"`
	SimulationID *string `json:"simulationId,omitempty"`
	Username     *string `json:"username,omitempty"`
	Token        *string `json:"token,omitempty"`
	OrgUUID      *string `json:"orgUuid,omitempty"`
	Status       *string `json:"status,omitempty"`
	UILink       *string `json:"uiLink,omitempty"`
}

// Validate reports the first problem with q, without contacting the server.
func (q AddFabricSimRequest) Validate() error {
	return pathName("fabricName", q.FabricName)
}

// Add records a fabric simulation and returns FM's message
// ("Fabric Simulation Added").
// Maps to POST /addFabricSim.
func (r *FabricSimsResource) Add(ctx context.Context, req AddFabricSimRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", err
	}
	return fabricMessage(ones_gfx.Call[string](r.transport, "POST", "addFabricSim", req, ones_gfx.OperationModeSynchronous, nil))
}

// List returns every fabric simulation.
// Maps to GET /getAllFabricSims.
func (r *FabricSimsResource) List(ctx context.Context) ([]FabricSim, error) {
	res, err := ones_gfx.Call[[]FabricSim](r.transport, "GET", "getAllFabricSims", nil, ones_gfx.OperationModeSynchronous, nil)
	if err != nil || res == nil {
		return nil, err
	}
	return *res, nil
}

// GetByName returns the simulation of fabric fabricName;
// *ones_gfx.NotFoundError when there is none.
// Maps to GET /getFabricSimByName/{name}.
func (r *FabricSimsResource) GetByName(ctx context.Context, fabricName string) (*FabricSim, error) {
	if err := pathName("name", fabricName); err != nil {
		return nil, err
	}
	return ones_gfx.Call[FabricSim](r.transport, "GET", "getFabricSimByName/"+fabricName, nil, ones_gfx.OperationModeSynchronous, nil)
}

// Delete removes the simulation of fabric fabricName and returns FM's
// message ("Fabric simulation deleted successfully").
// Maps to DELETE /delFabricSim/{name}.
func (r *FabricSimsResource) Delete(ctx context.Context, fabricName string) (string, error) {
	if err := pathName("name", fabricName); err != nil {
		return "", err
	}
	return fabricMessage(ones_gfx.Call[string](r.transport, "DELETE", "delFabricSim/"+fabricName, nil, ones_gfx.OperationModeSynchronous, nil))
}

// UpdateStatus sets the status of fabric fabricName's simulation and returns
// FM's message ("Fabric Simulation Status Updated"). FM answers 200 even when
// the fabric has no simulation.
// Maps to POST /updateFabricSimStatus.
func (r *FabricSimsResource) UpdateStatus(ctx context.Context, fabricName, status string) (string, error) {
	if err := firstErr(required("name", fabricName), required("status", status)); err != nil {
		return "", err
	}
	body := struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	}{fabricName, status}
	return fabricMessage(ones_gfx.Call[string](r.transport, "POST", "updateFabricSimStatus", body, ones_gfx.OperationModeSynchronous, nil))
}

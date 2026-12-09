package system_admin_usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

type repoStub struct {
	repository.SystemAdminRepository
	createdNode     *entity.DatabaseNode
	createdProvince string
	createdYear     *entity.ManagedAcademicYear
	route           []string
	node            *entity.DatabaseNode
	err             error
}

func (r *repoStub) CreateNode(_ context.Context, node entity.DatabaseNode) error {
	r.createdNode = &node
	return r.err
}

func (r *repoStub) CreateProvince(_ context.Context, code, _ string, _ bool) error {
	r.createdProvince = code
	return r.err
}

func (r *repoStub) CreateAcademicYear(_ context.Context, year entity.ManagedAcademicYear) error {
	r.createdYear = &year
	return r.err
}

func (r *repoStub) UpsertRoute(_ context.Context, province, year, node string, _ bool) error {
	r.route = []string{province, year, node}
	return r.err
}

func (r *repoStub) GetNode(context.Context, string) (*entity.DatabaseNode, error) {
	return r.node, r.err
}

func (r *repoStub) ListNodes(context.Context) ([]entity.DatabaseNode, error) {
	return []entity.DatabaseNode{{Code: "NODE_01", ConnectionEnv: "PROVINCE_DATABASE_URL_HN"}}, nil
}

type runtimeStub struct {
	reloads int
	env     map[string]bool
	pingErr error
}

func (r *runtimeStub) Reload(context.Context) error  { r.reloads++; return nil }
func (r *runtimeStub) EnvConfigured(env string) bool { return r.env[env] }
func (r *runtimeStub) Ping(context.Context, string) error {
	return r.pingErr
}

func TestCreateNodeValidatesConnectionVariable(t *testing.T) {
	for _, test := range []struct {
		name    string
		env     string
		wantErr bool
	}{
		{name: "province prefix", env: "province_database_url_hn", wantErr: false},
		{name: "node prefix", env: "NODE_DATABASE_URL_NODE_03", wantErr: false},
		{name: "unrelated secret", env: "JWT_SECRET", wantErr: true},
		{name: "central database", env: "DATABASE_URL", wantErr: true},
		{name: "bare prefix", env: "NODE_DATABASE_URL_", wantErr: true},
		{name: "invalid characters", env: "NODE_DATABASE_URL_A-B", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &repoStub{}
			runtime := &runtimeStub{}
			err := NewSystemAdminUseCase(repo, runtime).CreateNode(context.Background(), NodeInput{
				Code: "node_03", Name: "Node Hải Phòng", ConnectionEnv: test.env,
			})
			_, isValidation := IsValidationError(err)
			if test.wantErr != isValidation {
				t.Fatalf("CreateNode(%q) error = %v, want validation error %v", test.env, err, test.wantErr)
			}
			if test.wantErr {
				if repo.createdNode != nil {
					t.Fatal("invalid node was stored")
				}
				return
			}
			if repo.createdNode.Code != "NODE_03" || repo.createdNode.Status != entity.NodeStatusActive {
				t.Fatalf("stored node = %+v, want normalized active NODE_03", repo.createdNode)
			}
			if runtime.reloads != 1 {
				t.Fatalf("reloads = %d, want 1", runtime.reloads)
			}
		})
	}
}

func TestCreateNodeRejectsUnknownStatus(t *testing.T) {
	err := NewSystemAdminUseCase(&repoStub{}, &runtimeStub{}).CreateNode(context.Background(), NodeInput{
		Code: "NODE_01", Name: "Node", ConnectionEnv: "NODE_DATABASE_URL_X", Status: "deleted",
	})
	if _, ok := IsValidationError(err); !ok {
		t.Fatalf("error = %v, want validation error", err)
	}
}

func TestCreateProvinceNormalizesCode(t *testing.T) {
	repo := &repoStub{}
	if err := NewSystemAdminUseCase(repo, &runtimeStub{}).CreateProvince(context.Background(), ProvinceInput{
		Code: " hp ", Name: "Hải Phòng", IsActive: true,
	}); err != nil {
		t.Fatal(err)
	}
	if repo.createdProvince != "HP" {
		t.Fatalf("province code = %q, want HP", repo.createdProvince)
	}
	if err := NewSystemAdminUseCase(repo, &runtimeStub{}).CreateProvince(context.Background(), ProvinceInput{
		Code: "H", Name: "x",
	}); err == nil {
		t.Fatal("one-character province code was accepted")
	}
}

func TestCreateAcademicYearValidatesDates(t *testing.T) {
	useCase := NewSystemAdminUseCase(&repoStub{}, &runtimeStub{})
	for _, input := range []AcademicYearInput{
		{Code: "2027", DisplayName: "x", StartsOn: "2027-09-01", EndsOn: "2028-08-31"},
		{Code: "2027-2028", DisplayName: "x", StartsOn: "2027-09-01", EndsOn: "2026-08-31"},
		{Code: "2027-2028", DisplayName: "x", StartsOn: "01/09/2027", EndsOn: "2028-08-31"},
		{Code: "2027-2028", DisplayName: " ", StartsOn: "2027-09-01", EndsOn: "2028-08-31"},
	} {
		if _, ok := IsValidationError(useCase.CreateAcademicYear(context.Background(), input)); !ok {
			t.Fatalf("CreateAcademicYear(%+v) was not rejected", input)
		}
	}

	repo := &repoStub{}
	if err := NewSystemAdminUseCase(repo, &runtimeStub{}).CreateAcademicYear(context.Background(), AcademicYearInput{
		Code: "2027-2028", DisplayName: "Năm học 2027-2028", StartsOn: "2027-09-01", EndsOn: "2028-08-31",
	}); err != nil {
		t.Fatal(err)
	}
	if repo.createdYear == nil || repo.createdYear.StartsOn.Year() != 2027 {
		t.Fatalf("stored year = %+v", repo.createdYear)
	}
}

func TestSaveRouteNormalizesAndReloads(t *testing.T) {
	repo := &repoStub{}
	runtime := &runtimeStub{}
	if err := NewSystemAdminUseCase(repo, runtime).SaveRoute(context.Background(), RouteInput{
		ProvinceCode: "hn", YearCode: " 2027-2028 ", NodeCode: "node_02", IsActive: true,
	}); err != nil {
		t.Fatal(err)
	}
	if repo.route[0] != "HN" || repo.route[1] != "2027-2028" || repo.route[2] != "NODE_02" {
		t.Fatalf("route = %v", repo.route)
	}
	if runtime.reloads != 1 {
		t.Fatalf("reloads = %d, want 1", runtime.reloads)
	}

	repo.err = repository.ErrRouteReferenceMissing
	if err := NewSystemAdminUseCase(repo, runtime).SaveRoute(context.Background(), RouteInput{
		ProvinceCode: "HN", YearCode: "2027-2028", NodeCode: "NOPE",
	}); !errors.Is(err, repository.ErrRouteReferenceMissing) {
		t.Fatalf("error = %v, want ErrRouteReferenceMissing", err)
	}
	if runtime.reloads != 1 {
		t.Fatal("failed save must not reload routes")
	}
}

func TestCheckNodeHidesDriverErrors(t *testing.T) {
	node := &entity.DatabaseNode{Code: "NODE_01", ConnectionEnv: "PROVINCE_DATABASE_URL_HN"}

	health, err := NewSystemAdminUseCase(&repoStub{node: node}, &runtimeStub{}).CheckNode(context.Background(), "NODE_01")
	if err != nil || health.EnvConfigured || health.Reachable {
		t.Fatalf("health = %+v, %v; want unconfigured", health, err)
	}

	runtime := &runtimeStub{
		env:     map[string]bool{"PROVINCE_DATABASE_URL_HN": true},
		pingErr: errors.New("failed to connect to `user=secret password=hunter2`"),
	}
	health, err = NewSystemAdminUseCase(&repoStub{node: node}, runtime).CheckNode(context.Background(), "NODE_01")
	if err != nil || health.Reachable {
		t.Fatalf("health = %+v, %v; want unreachable", health, err)
	}
	if health.Message != "Unable to connect to the database" {
		t.Fatalf("message %q leaks driver details", health.Message)
	}

	runtime.pingErr = nil
	health, _ = NewSystemAdminUseCase(&repoStub{node: node}, runtime).CheckNode(context.Background(), "NODE_01")
	if !health.Reachable {
		t.Fatalf("health = %+v, want reachable", health)
	}
}

func TestListNodesReportsEnvConfiguration(t *testing.T) {
	nodes, err := NewSystemAdminUseCase(&repoStub{}, &runtimeStub{
		env: map[string]bool{"PROVINCE_DATABASE_URL_HN": true},
	}).ListNodes(context.Background())
	if err != nil || len(nodes) != 1 || !nodes[0].EnvConfigured {
		t.Fatalf("nodes = %+v, %v", nodes, err)
	}
}

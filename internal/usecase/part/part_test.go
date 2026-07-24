package part

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type MockRepository struct {
	InsertFunc        func(ctx context.Context, part Part) error
	GetAllFunc        func(ctx context.Context) ([]Part, error)
	GetByCategoryFunc func(ctx context.Context, category string) ([]Part, error)
	UpdateFunc        func(ctx context.Context, part Part) (Part, error)
	DeleteFunc        func(ctx context.Context, id uuid.UUID) error
}

func (m *MockRepository) Insert(ctx context.Context, p Part) error {
	return m.InsertFunc(ctx, p)
}
func (m *MockRepository) GetAll(ctx context.Context) ([]Part, error) {
	return m.GetAllFunc(ctx)
}
func (m *MockRepository) GetByCategory(ctx context.Context, category string) ([]Part, error) {
	return m.GetByCategoryFunc(ctx, category)
}
func (m *MockRepository) Update(ctx context.Context, p Part) (Part, error) {
	return m.UpdateFunc(ctx, p)
}
func (m *MockRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return m.DeleteFunc(ctx, id)
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name    string
		part    Part
		mockErr error
		wantErr bool
	}{
		// O Usecase.Create gera o ID antes de chamar o Validate(), então não precisamos passar ID aqui
		{"Success", Part{Name: "Filtro", Category: "Motor", CurrentStock: 10, CriticalityLevel: 3}, nil, false},
		{"Success - Zero values allowed", Part{Name: "Filtro", Category: "Motor", AverageDailySales: 0, LeadTimeDays: 0, MinimumStock: 0, CurrentStock: 0, UnitCost: 0, CriticalityLevel: 3}, nil, false},
		{"Success - Criticality lower bound (1)", Part{Name: "Filtro", Category: "Motor", CriticalityLevel: 1}, nil, false},
		{"Success - Criticality upper bound (5)", Part{Name: "Filtro", Category: "Motor", CriticalityLevel: 5}, nil, false},
		{"Repo Error", Part{Name: "Filtro", Category: "Motor", CriticalityLevel: 3}, errors.New("db error"), true},

		// Erros de Validação
		{"Validation Error - Missing Name", Part{Category: "Motor", CriticalityLevel: 3}, nil, true},
		{"Validation Error - Missing Category", Part{Name: "Filtro", CriticalityLevel: 3}, nil, true},
		{"Validation Error - Negative Sales", Part{Name: "Filtro", Category: "Motor", AverageDailySales: -1, LeadTimeDays: 1, MinimumStock: 1, CriticalityLevel: 3}, nil, true},
		{"Validation Error - Negative Lead Time", Part{Name: "Filtro", Category: "Motor", AverageDailySales: 1, LeadTimeDays: -1, MinimumStock: 1, CriticalityLevel: 3}, nil, true},
		{"Validation Error - Negative Min Stock", Part{Name: "Filtro", Category: "Motor", AverageDailySales: 1, LeadTimeDays: 1, MinimumStock: -1, CriticalityLevel: 3}, nil, true},
		{"Validation Error - Negative Current Stock", Part{Name: "Filtro", Category: "Motor", CurrentStock: -1, CriticalityLevel: 3}, nil, true},
		{"Validation Error - Negative Unit Cost", Part{Name: "Filtro", Category: "Motor", UnitCost: -0.01, CriticalityLevel: 3}, nil, true},
		{"Validation Error - Invalid Criticality High", Part{Name: "Filtro", Category: "Motor", AverageDailySales: 1, LeadTimeDays: 1, MinimumStock: 1, CriticalityLevel: 6}, nil, true},
		{"Validation Error - Invalid Criticality Low", Part{Name: "Filtro", Category: "Motor", AverageDailySales: 1, LeadTimeDays: 1, MinimumStock: 1, CriticalityLevel: 0}, nil, true},
		{"Validation Error - Negative Criticality", Part{Name: "Filtro", Category: "Motor", CriticalityLevel: -1}, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockRepository{
				InsertFunc: func(ctx context.Context, p Part) error { return tt.mockErr },
			}
			svc := NewPart(repo)
			_, err := svc.Create(context.Background(), tt.part)

			if (err != nil) != tt.wantErr {
				t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestList(t *testing.T) {
	tests := []struct {
		name    string
		mockRes []Part
		mockErr error
		wantErr bool
	}{
		{"Success", []Part{{Name: "Filtro"}}, nil, false},
		{"Repo Error", nil, errors.New("db error"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockRepository{
				GetAllFunc: func(ctx context.Context) ([]Part, error) { return tt.mockRes, tt.mockErr },
			}
			svc := NewPart(repo)
			_, err := svc.List(context.Background())

			if (err != nil) != tt.wantErr {
				t.Errorf("List() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestReadByCategory(t *testing.T) {
	tests := []struct {
		name     string
		category string // Adicionado para testar validação de entrada vazia
		mockRes  []Part
		mockErr  error
		wantErr  bool
	}{
		{"Success", "Motor", []Part{{Name: "Filtro", Category: "Motor"}}, nil, false},
		{"Validation Error - Empty Category", "", nil, nil, true}, // Nova validação do Usecase
		{"Repo Error", "Motor", nil, errors.New("db error"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockRepository{
				GetByCategoryFunc: func(ctx context.Context, category string) ([]Part, error) { return tt.mockRes, tt.mockErr },
			}
			svc := NewPart(repo)
			_, err := svc.ReadByCategory(context.Background(), tt.category)

			if (err != nil) != tt.wantErr {
				t.Errorf("ReadByCategory() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	validID := uuid.New() // Precisamos de um ID válido para o Update passar na validação

	tests := []struct {
		name    string
		part    Part
		mockErr error
		wantErr bool
	}{
		{"Success", Part{ID: validID, Name: "Filtro", Category: "Motor", CurrentStock: 15, CriticalityLevel: 3}, nil, false},
		{"Validation Error - Missing ID", Part{Name: "Filtro", Category: "Motor", CurrentStock: 15, CriticalityLevel: 3}, nil, true}, // Faltou o ID
		{"Validation Error - Missing Name", Part{ID: validID, Category: "Motor", CriticalityLevel: 3}, nil, true},
		{"Validation Error - Missing Category", Part{ID: validID, Name: "Filtro", CriticalityLevel: 3}, nil, true},
		{"Repo Error", Part{ID: validID, Name: "Filtro", Category: "Motor", CriticalityLevel: 3}, errors.New("db error"), true},
		
		// Demais Validações
		{"Validation Error - Negative Sales", Part{ID: validID, Name: "Filtro", Category: "Motor", AverageDailySales: -1, LeadTimeDays: 1, MinimumStock: 1, CriticalityLevel: 3}, nil, true},
		{"Validation Error - Negative Lead Time", Part{ID: validID, Name: "Filtro", Category: "Motor", AverageDailySales: 1, LeadTimeDays: -1, MinimumStock: 1, CriticalityLevel: 3}, nil, true},
		{"Validation Error - Negative Min Stock", Part{ID: validID, Name: "Filtro", Category: "Motor", AverageDailySales: 1, LeadTimeDays: 1, MinimumStock: -1, CriticalityLevel: 3}, nil, true},
		{"Validation Error - Invalid Criticality High", Part{ID: validID, Name: "Filtro", Category: "Motor", AverageDailySales: 1, LeadTimeDays: 1, MinimumStock: 1, CriticalityLevel: 6}, nil, true},
		{"Validation Error - Invalid Criticality Low", Part{ID: validID, Name: "Filtro", Category: "Motor", AverageDailySales: 1, LeadTimeDays: 1, MinimumStock: 1, CriticalityLevel: 0}, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockRepository{
				UpdateFunc: func(ctx context.Context, p Part) (Part, error) { return p, tt.mockErr },
			}
			svc := NewPart(repo)
			_, err := svc.Update(context.Background(), tt.part)

			if (err != nil) != tt.wantErr {
				t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name    string
		id      uuid.UUID // Adicionado para testar validação de ID vazio
		mockErr error
		wantErr bool
	}{
		{"Success", uuid.New(), nil, false},
		{"Validation Error - Nil ID", uuid.Nil, nil, true}, // Nova validação do Usecase
		{"Repo Error", uuid.New(), errors.New("db error"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockRepository{
				DeleteFunc: func(ctx context.Context, id uuid.UUID) error { return tt.mockErr },
			}
			svc := NewPart(repo)
			err := svc.Delete(context.Background(), tt.id)

			if (err != nil) != tt.wantErr {
				t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPriority(t *testing.T) {
	idA := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	idB := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	idC := uuid.MustParse("00000000-0000-0000-0000-000000000003")
	idD := uuid.MustParse("00000000-0000-0000-0000-000000000004")
	idE := uuid.MustParse("00000000-0000-0000-0000-000000000005")

	tests := []struct {
		name      string
		mockParts []Part
		mockErr   error
		wantIDs   []uuid.UUID
		wantErr   bool
	}{
		{
			name:    "Repo Error",
			mockErr: errors.New("db error"),
			wantErr: true,
		},
		{
			name: "Success - Filter Healthy Stock",
			mockParts: []Part{
				{ID: idA, Name: "Precisa Reposicao", CurrentStock: 5, MinimumStock: 10, AverageDailySales: 1, LeadTimeDays: 2, CriticalityLevel: 1},
				{ID: idB, Name: "Estoque Saudavel 1", CurrentStock: 20, MinimumStock: 10, AverageDailySales: 1, LeadTimeDays: 2, CriticalityLevel: 1},
				{ID: idC, Name: "Estoque Saudavel 2", CurrentStock: 50, MinimumStock: 10, AverageDailySales: 0, LeadTimeDays: 0, CriticalityLevel: 1},
			},
			wantIDs: []uuid.UUID{idA},
			wantErr: false,
		},
		{
			name: "Success - Complete Cascade Sorting Rule",
			mockParts: []Part{
				{ID: idA, Name: "A", CurrentStock: 0, MinimumStock: 100, AverageDailySales: 1, LeadTimeDays: 0, CriticalityLevel: 1},
				{ID: idB, Name: "A", CurrentStock: 50, MinimumStock: 100, AverageDailySales: 1, LeadTimeDays: 0, CriticalityLevel: 2},
				{ID: idC, Name: "A", CurrentStock: 50, MinimumStock: 100, AverageDailySales: 10, LeadTimeDays: 0, CriticalityLevel: 2},
				{ID: idD, Name: "B", CurrentStock: 50, MinimumStock: 100, AverageDailySales: 10, LeadTimeDays: 0, CriticalityLevel: 2},
				{ID: idE, Name: "Z", CurrentStock: 0, MinimumStock: 200, AverageDailySales: 1, LeadTimeDays: 0, CriticalityLevel: 1},
			},
			wantIDs: []uuid.UUID{idE, idC, idD, idB, idA},
			wantErr: false,
		},
		{
			name: "Extreme Scenarios - Negative Stock, Zero Sales, High Lead Time",
			mockParts: []Part{
				{ID: idA, Name: "Estoque Negativo", CurrentStock: -5, MinimumStock: 10, AverageDailySales: 2, LeadTimeDays: 5, CriticalityLevel: 3},
				{ID: idB, Name: "Venda Zero", CurrentStock: 5, MinimumStock: 10, AverageDailySales: 0, LeadTimeDays: 10, CriticalityLevel: 2},
				{ID: idC, Name: "Lead Time Alto", CurrentStock: 100, MinimumStock: 20, AverageDailySales: 5, LeadTimeDays: 60, CriticalityLevel: 4},
			},
			wantIDs: []uuid.UUID{
				idC,
				idA,
				idB,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockRepository{
				GetAllFunc: func(ctx context.Context) ([]Part, error) { return tt.mockParts, tt.mockErr },
			}
			svc := NewPart(repo)
			got, err := svc.RestockPriority(context.Background())

			if (err != nil) != tt.wantErr {
				t.Errorf("Priority() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if len(got) != len(tt.wantIDs) {
					t.Fatalf("Priority() returned %d items, want %d", len(got), len(tt.wantIDs))
				}
				for i, p := range got {
					if p.PartID != tt.wantIDs[i] {
						t.Errorf("Priority() order mismatch at index %d: got ID %v, want %v", i, p.PartID, tt.wantIDs[i])
					}
				}
			}
		})
	}
}
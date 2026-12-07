package usecase

import (
	"context"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	"project-rental-alat-musik/internal/model/entity"
	httpmodel "project-rental-alat-musik/internal/model/http"
	"strings"
)

type instrumentUsecase struct {
	repo domain.InstrumentRepository
}

func NewInstrumentUsecase(repo domain.InstrumentRepository) domain.InstrumentUsecase {
	return &instrumentUsecase{repo: repo}
}

func (u *instrumentUsecase)Create(ctx context.Context, req httpmodel.InstrumentRequest) (*httpmodel.InstrumentResponse, error) {
	// 1. Rapikan dan validasi
	name := strings.TrimSpace(req.Name)
	category := strings.TrimSpace(req.Category)
	if name == "" || category == "" || req.Stock < 0 ||  req.Cost <= 0{
		return nil, model.ErrInvalidInput
	}

	// 2. Simpan ke repository
	instrument := &entity.Instrument{
		Name: name,
		Category: category,
		Stock: req.Stock,
		DamagedStock: 0,
		Cost: req.Cost,
		Condition: "good",
	}

	if err := u.repo.Create(ctx, instrument); err != nil {
		return nil, err
	}

	return &httpmodel.InstrumentResponse{
		ID: instrument.ID,
		Name: instrument.Name,
		Category: instrument.Category,
		Stock: instrument.Stock,
		Cost: instrument.Cost,
		DamagedStock: instrument.DamagedStock,
		Condition: instrument.Condition,
	}, nil

}
	
func (u *instrumentUsecase)GetAll(ctx context.Context) ([]httpmodel.InstrumentResponse, error) {
	instruments, err := u.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	// 2. Slice penampung
	res := make([]httpmodel.InstrumentResponse, 0, len(instruments))
	for _, ins := range instruments {
		res = append(res, httpmodel.InstrumentResponse{
			ID: ins.ID,
			Name: ins.Name,
			Category: ins.Category,
			Stock: ins.Stock,
			Cost: ins.Cost,
			DamagedStock: ins.DamagedStock,
			Condition: ins.Condition,
		})
	}
	return res, nil
}
	
func (u *instrumentUsecase) GetByID(ctx context.Context, id uint) (*httpmodel.InstrumentResponse, error) {
	instrument, err := u.repo.GetByID(ctx, id) 
	if err != nil {
		return nil, err
	}

	return &httpmodel.InstrumentResponse{
		ID: instrument.ID,
		Name: instrument.Name,
		Category: instrument.Category,
		Stock: instrument.Stock,
		Cost: instrument.Cost,
		DamagedStock: instrument.DamagedStock,
		Condition: instrument.Condition,
	}, nil
}
	
func (u *instrumentUsecase) Update(ctx context.Context, id uint, req httpmodel.InstrumentRequest) (*httpmodel.InstrumentResponse, error) {
	// 1. Rapikan dan validasi
	name := strings.TrimSpace(req.Name)
	category := strings.TrimSpace(req.Category)
	if name == "" || category == "" || req.Stock < 0 ||  req.Cost <= 0{
		return nil, model.ErrInvalidInput
	}
	
	// 2. Panggil berdasarkan id
	instrument, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	// 3. Ubah field instrument yang sudah diambil, lalu simpan
	instrument.Name = name
	instrument.Category = category
	instrument.Stock = req.Stock
	instrument.Cost = req.Cost

	if err := u.repo.Update(ctx, instrument); err != nil {
		return nil, err
	}
	return &httpmodel.InstrumentResponse{
		ID: instrument.ID,
		Name: instrument.Name,
		Category: instrument.Category,
		Stock: instrument.Stock,
		Cost: instrument.Cost,
		DamagedStock: instrument.DamagedStock,
		Condition: instrument.Condition,
	}, nil
}
	
func (u *instrumentUsecase) Delete(ctx context.Context, id uint) error {
	if _, err := u.repo.GetByID(ctx, id); err != nil {
		return err
	}
	return u.repo.Delete(ctx, id)
}

func (u *instrumentUsecase) Repair(ctx context.Context, id uint, req httpmodel.RepairInstrumentRequest) (*httpmodel.InstrumentResponse, error) {
	if id == 0 || req.Quantity <= 0 {
		return nil, model.ErrInvalidInput
	}

	instrument, err := u.repo.Repair(ctx, id, req.Quantity)
	if err != nil {
		return nil, err
	}

	return &httpmodel.InstrumentResponse{
		ID: instrument.ID,
		Name: instrument.Name,
		Category: instrument.Category,
		Stock: instrument.Stock,
		Cost: instrument.Cost,
		DamagedStock: instrument.DamagedStock,
		Condition: instrument.Condition,
	}, nil
}
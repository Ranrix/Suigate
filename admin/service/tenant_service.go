package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"sui-admin/models"
	"sui-admin/pkg/e"
	"sui-admin/repository"
)

var ErrTenantCacheInvalidation = errors.New("tenant update persisted but Redis cache invalidation failed")

type TenantCreateParams struct {
	Id       string
	Name     string
	Rps      float64
	Burst    int
	DailyCap int
}

type TenantUpdateParams struct {
	Name     *string
	Rps      *float64
	Burst    *int
	DailyCap *int
}

func ListTenants(params models.TenantListParams) ([]models.Tenants, int64, error) {
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 || params.PageSize > 200 {
		params.PageSize = 20
	}
	return repository.GetTenantList(params)
}

func GetTenantDetail(id string) (*models.Tenants, error) {
	if strings.TrimSpace(id) == "" {
		return nil, e.ErrTenantNotFound
	}
	return repository.GetTenantById(id)
}

func CreateTenant(p TenantCreateParams) error {
	if strings.TrimSpace(p.Id) == "" || strings.TrimSpace(p.Name) == "" {
		return e.ErrParamsInvalid
	}
	if p.Rps <= 0 || p.Burst <= 0 || p.DailyCap < 0 {
		return e.ErrParamsInvalid
	}

	exists, err := repository.CheckTenantIdExists(p.Id)
	if err != nil {
		return err
	}
	if exists {
		return e.ErrTenantIdExists
	}

	now := time.Now()
	tenant := &models.Tenants{
		Id:        p.Id,
		Name:      p.Name,
		Rps:       p.Rps,
		Burst:     p.Burst,
		DailyCap:  p.DailyCap,
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}
	return repository.CreateTenant(tenant)
}

func UpdateTenant(id string, p TenantUpdateParams) error {
	updates := map[string]interface{}{"updated_at": time.Now()}

	if p.Name != nil {
		if strings.TrimSpace(*p.Name) == "" {
			return e.ErrParamsInvalid
		}
		updates["name"] = *p.Name
	}
	if p.Rps != nil {
		if *p.Rps <= 0 {
			return e.ErrParamsInvalid
		}
		updates["rps"] = *p.Rps
	}
	if p.Burst != nil {
		if *p.Burst <= 0 {
			return e.ErrParamsInvalid
		}
		updates["burst"] = *p.Burst
	}
	if p.DailyCap != nil {
		if *p.DailyCap < 0 {
			return e.ErrParamsInvalid
		}
		updates["daily_cap"] = *p.DailyCap
	}
	if err := repository.UpdateTenant(id, updates); err != nil {
		return err
	}
	if err := repository.InvalidateTenantCache(id); err != nil {
		return fmt.Errorf("%w: %w", ErrTenantCacheInvalidation, err)
	}
	return nil
}

func SuspendTenant(id string) error {
	if err := repository.UpdateTenantStatus(id, "active", "suspended"); err != nil {
		if !errors.Is(err, e.ErrTenantStatusConflict) {
			return err
		}
		current, lookupErr := repository.GetTenantById(id)
		if lookupErr != nil || current.Status != "suspended" {
			return err
		}
	}
	if err := repository.InvalidateTenantCache(id); err != nil {
		return fmt.Errorf("%w: %w", ErrTenantCacheInvalidation, err)
	}
	return nil
}

func ActivateTenant(id string) error {
	if err := repository.UpdateTenantStatus(id, "suspended", "active"); err != nil {
		if !errors.Is(err, e.ErrTenantStatusConflict) {
			return err
		}
		current, lookupErr := repository.GetTenantById(id)
		if lookupErr != nil || current.Status != "active" {
			return err
		}
	}
	if err := repository.InvalidateTenantCache(id); err != nil {
		return fmt.Errorf("%w: %w", ErrTenantCacheInvalidation, err)
	}
	return nil
}

func DeleteTenant(id string) error {
	return repository.DeleteTenantWithCacheInvalidation(id)
}

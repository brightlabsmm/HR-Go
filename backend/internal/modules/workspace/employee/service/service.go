package service

import (
	"context"
	"crypto/rand"
	"math"
	"math/big"
	"strings"
	"time"

	"hrgo/backend/internal/modules/workspace/employee/mapper"
	"hrgo/backend/internal/modules/workspace/employee/models"
	"hrgo/backend/internal/modules/workspace/employee/repository"
	"hrgo/backend/internal/modules/workspace/employee/request"
	"hrgo/backend/internal/modules/workspace/employee/response"
	apperrors "hrgo/backend/internal/shared/errors"
	"hrgo/backend/internal/shared/security"
)

type Service interface {
	Create(ctx context.Context, orgID string, req request.CreateEmployeeRequest) (*response.EmployeeResponse, *apperrors.Error)
	GetByID(ctx context.Context, orgID, id string) (*response.EmployeeResponse, *apperrors.Error)
	List(ctx context.Context, orgID string, q request.ListEmployeesQuery) (*response.EmployeeListResponse, *apperrors.Error)
	GetSummary(ctx context.Context, orgID, branchID string) (*response.EmployeeSummaryResponse, *apperrors.Error)
	// Update changes an employee. A different role is refused unless canAssignRole is true.
	Update(ctx context.Context, orgID, id string, canAssignRole bool, req request.UpdateEmployeeRequest) (*response.EmployeeResponse, *apperrors.Error)
	Delete(ctx context.Context, orgID, id string) *apperrors.Error
	GetPositionHistory(ctx context.Context, orgID, id string, q request.ListPositionHistoryQuery) ([]response.PositionHistoryResponse, int, int, int64, *apperrors.Error)
	ChangePosition(ctx context.Context, orgID, id string, req request.ChangePositionRequest) (*response.EmployeeResponse, *apperrors.Error)
}

type service struct {
	repo repository.Repository
}

func New(repo repository.Repository) Service {
	return &service{repo: repo}
}

func generateTemporaryPassword() (string, error) {
	const (
		upper   = "ABCDEFGHJKLMNPQRSTUVWXYZ"
		lower   = "abcdefghijkmnopqrstuvwxyz"
		digits  = "23456789"
		special = "!@#$%"
	)
	all := upper + lower + digits + special

	buf := make([]byte, 12)
	reqSets := []string{upper, upper, lower, lower, digits, digits, special}
	for i, set := range reqSets {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(set))))
		if err != nil {
			return "", err
		}
		buf[i] = set[idx.Int64()]
	}

	for i := len(reqSets); i < 12; i++ {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(all))))
		if err != nil {
			return "", err
		}
		buf[i] = all[idx.Int64()]
	}

	for i := len(buf) - 1; i > 0; i-- {
		j, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return "", err
		}
		buf[i], buf[j.Int64()] = buf[j.Int64()], buf[i]
	}

	return string(buf), nil
}

func (s *service) Create(ctx context.Context, orgID string, req request.CreateEmployeeRequest) (*response.EmployeeResponse, *apperrors.Error) {
	code := strings.TrimSpace(req.EmployeeCode)
	firstName := strings.TrimSpace(req.FirstName)
	lastName := strings.TrimSpace(req.LastName)

	var validationIssues []apperrors.FieldIssue

	if code == "" {
		autoCode, err := s.repo.GetNextEmployeeCode(ctx, orgID)
		if err != nil {
			return nil, apperrors.Internal()
		}
		code = autoCode
	} else if len(code) > 50 {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "employeeCode", Message: "Employee code must not exceed 50 characters."})
	}

	if firstName == "" {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "firstName", Message: "First name is required."})
	} else if len(firstName) > 100 {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "firstName", Message: "First name must not exceed 100 characters."})
	}

	if lastName == "" {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "lastName", Message: "Last name is required."})
	} else if len(lastName) > 100 {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "lastName", Message: "Last name must not exceed 100 characters."})
	}

	var email *string
	if req.Email != nil && strings.TrimSpace(*req.Email) != "" {
		em := strings.TrimSpace(*req.Email)
		email = &em
	} else {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "email", Message: "Work email is required."})
	}

	if req.BranchID == nil || strings.TrimSpace(*req.BranchID) == "" {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "branchId", Message: "Branch is required."})
	}

	if req.DepartmentID == nil || strings.TrimSpace(*req.DepartmentID) == "" {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "departmentId", Message: "Department is required."})
	}

	if req.PositionID == nil || strings.TrimSpace(*req.PositionID) == "" {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "positionId", Message: "Position is required."})
	}

	if req.RoleID == nil || strings.TrimSpace(*req.RoleID) == "" {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "roleId", Message: "Role is required."})
	}

	var phone *string
	if req.Phone != nil && strings.TrimSpace(*req.Phone) != "" {
		ph := strings.TrimSpace(*req.Phone)
		phone = &ph
	}

	var dateOfJoining *time.Time
	if req.DateOfJoining != nil && strings.TrimSpace(*req.DateOfJoining) != "" {
		d, err := mapper.ParseDate(*req.DateOfJoining)
		if err != nil {
			validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "dateOfJoining", Message: "Invalid date format, expected YYYY-MM-DD."})
		} else {
			dateOfJoining = d
		}
	}

	var dateOfBirth *time.Time
	if req.DateOfBirth == nil || strings.TrimSpace(*req.DateOfBirth) == "" {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "dateOfBirth", Message: "Date of birth is required."})
	} else {
		d, err := mapper.ParseDate(*req.DateOfBirth)
		if err != nil {
			validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "dateOfBirth", Message: "Invalid date format, expected YYYY-MM-DD."})
		} else {
			dateOfBirth = d
		}
	}

	if req.Gender == nil || strings.TrimSpace(*req.Gender) == "" {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "gender", Message: "Gender is required."})
	}

	if req.Nationality == nil || strings.TrimSpace(*req.Nationality) == "" {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "nationality", Message: "Nationality is required."})
	}

	if req.EmergencyContact == nil || strings.TrimSpace(*req.EmergencyContact) == "" {
		validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "emergencyContact", Message: "Emergency contact is required."})
	}

	if len(validationIssues) > 0 {
		return nil, apperrors.ValidationFailed(validationIssues)
	}

	if err := s.validateOrgReferences(ctx, orgID, req.BranchID, req.DepartmentID, req.PositionID, req.RoleID); err != nil {
		return nil, err
	}

	// Check code uniqueness
	existingCode, err := s.repo.FindByCode(ctx, orgID, code)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if existingCode != nil {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{
			{Field: "employeeCode", Message: "This employee code is already in use."},
		})
	}

	// Check email uniqueness if email provided
	if email != nil {
		existingEmail, err := s.repo.FindByEmail(ctx, orgID, *email)
		if err != nil {
			return nil, apperrors.Internal()
		}
		if existingEmail != nil {
			return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{
				{Field: "email", Message: "This email is already in use by another employee."},
			})
		}
	}

	status := "ACTIVE"
	if req.EmploymentStatus != nil && *req.EmploymentStatus != "" {
		status = strings.ToUpper(strings.TrimSpace(*req.EmploymentStatus))
	}

	emp := models.Employee{
		OrganizationID:   orgID,
		EmployeeCode:     code,
		FirstName:        firstName,
		LastName:         lastName,
		Email:            email,
		Phone:            phone,
		BranchID:         req.BranchID,
		DepartmentID:     req.DepartmentID,
		PositionID:       req.PositionID,
		DateOfJoining:    dateOfJoining,
		EmploymentStatus: status,
	}

	var profile *models.EmployeeProfile
	if dateOfBirth != nil || req.Gender != nil || req.Nationality != nil || req.MaritalStatus != nil || req.Address != nil || req.EmergencyContact != nil {
		profile = &models.EmployeeProfile{
			OrganizationID:   orgID,
			DateOfBirth:      dateOfBirth,
			Gender:           req.Gender,
			Nationality:      req.Nationality,
			MaritalStatus:    req.MaritalStatus,
			Address:          req.Address,
			EmergencyContact: req.EmergencyContact,
		}
	}

	tempPassword, err := generateTemporaryPassword()
	if err != nil {
		return nil, apperrors.Internal()
	}
	passHash, err := security.HashPassword(tempPassword)
	if err != nil {
		return nil, apperrors.Internal()
	}

	account := &models.OrganizationAccount{
		OrganizationID:     orgID,
		Identifier:         code,
		PasswordHash:       passHash,
		Status:             "ACTIVE",
		MustChangePassword: true,
	}

	if err := s.repo.Create(ctx, &emp, profile, account, req.RoleID); err != nil {
		return nil, apperrors.Internal()
	}

	// Re-fetch populated employee
	createdEmp, err := s.repo.FindByID(ctx, orgID, emp.ID)
	if err != nil || createdEmp == nil {
		res := mapper.ToEmployeeResponse(&emp, profile)
		res.GeneratedPassword = &tempPassword
		return &res, nil
	}

	res := mapper.ToEmployeeResponse(createdEmp, profile)
	res.GeneratedPassword = &tempPassword
	return &res, nil
}

func (s *service) GetByID(ctx context.Context, orgID, id string) (*response.EmployeeResponse, *apperrors.Error) {
	emp, err := s.repo.FindByID(ctx, orgID, id)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if emp == nil {
		return nil, apperrors.NotFound("Employee not found.")
	}

	profile, err := s.repo.GetProfile(ctx, orgID, id)
	if err != nil {
		return nil, apperrors.Internal()
	}

	res := mapper.ToEmployeeResponse(emp, profile)
	return &res, nil
}

func (s *service) List(ctx context.Context, orgID string, q request.ListEmployeesQuery) (*response.EmployeeListResponse, *apperrors.Error) {
	items, total, err := s.repo.List(ctx, orgID, q)
	if err != nil {
		return nil, apperrors.Internal()
	}

	page := q.Page
	if page < 1 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if totalPages < 1 {
		totalPages = 1
	}

	responses := make([]response.EmployeeResponse, len(items))
	for i := range items {
		responses[i] = mapper.ToEmployeeResponse(&items[i], nil)
	}

	return &response.EmployeeListResponse{
		Items: responses,
		Pagination: response.PaginationMeta{
			Total:       total,
			Page:        page,
			PageSize:    pageSize,
			TotalPages:  totalPages,
			HasNextPage: page < totalPages,
			HasPrevPage: page > 1,
		},
	}, nil
}

func (s *service) Update(ctx context.Context, orgID, id string, canAssignRole bool, req request.UpdateEmployeeRequest) (*response.EmployeeResponse, *apperrors.Error) {
	emp, err := s.repo.FindByID(ctx, orgID, id)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if emp == nil {
		return nil, apperrors.NotFound("Employee not found.")
	}

	// Checked before anything is written: a position change below is recorded right away.
	if !canAssignRole && req.RoleID != nil && *req.RoleID != "" {
		if emp.RoleID == nil || *emp.RoleID != *req.RoleID {
			return nil, apperrors.Forbidden("You do not have permission to change an employee's role.")
		}
		// The role is unchanged, so leave role assignments alone.
		req.RoleID = nil
	}

	var validationIssues []apperrors.FieldIssue

	if req.FirstName != nil {
		fn := strings.TrimSpace(*req.FirstName)
		if fn == "" {
			validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "firstName", Message: "First name cannot be empty."})
		} else {
			emp.FirstName = fn
		}
	}

	if req.LastName != nil {
		ln := strings.TrimSpace(*req.LastName)
		if ln == "" {
			validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "lastName", Message: "Last name cannot be empty."})
		} else {
			emp.LastName = ln
		}
	}

	if req.Email != nil {
		em := strings.TrimSpace(*req.Email)
		if em == "" {
			emp.Email = nil
		} else {
			existingEmail, err := s.repo.FindByEmail(ctx, orgID, em)
			if err != nil {
				return nil, apperrors.Internal()
			}
			if existingEmail != nil && existingEmail.ID != emp.ID {
				validationIssues = append(validationIssues, apperrors.FieldIssue{
					Field: "email", Message: "This email is already in use by another employee.",
				})
			} else {
				emp.Email = &em
			}
		}
	}

	if req.Phone != nil {
		ph := strings.TrimSpace(*req.Phone)
		if ph == "" {
			emp.Phone = nil
		} else {
			emp.Phone = &ph
		}
	}

	if req.BranchID != nil {
		emp.BranchID = req.BranchID
	}
	if req.DepartmentID != nil {
		emp.DepartmentID = req.DepartmentID
	}
	if req.PositionID != nil {
		if (emp.PositionID == nil && req.PositionID != nil) || (emp.PositionID != nil && *emp.PositionID != *req.PositionID) {
			// Record position history
			history := models.EmployeePositionHistory{
				OrganizationID: orgID,
				EmployeeID:     emp.ID,
				OldPositionID:  emp.PositionID,
				NewPositionID:  *req.PositionID,
				EffectiveDate:  time.Now().UTC(),
			}
			_ = s.repo.AddPositionHistory(ctx, &history)
		}
		emp.PositionID = req.PositionID
	}

	if req.DateOfJoining != nil {
		if strings.TrimSpace(*req.DateOfJoining) == "" {
			emp.DateOfJoining = nil
		} else {
			d, err := mapper.ParseDate(*req.DateOfJoining)
			if err != nil {
				validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "dateOfJoining", Message: "Invalid date format, expected YYYY-MM-DD."})
			} else {
				emp.DateOfJoining = d
			}
		}
	}

	if req.EmploymentStatus != nil && *req.EmploymentStatus != "" {
		emp.EmploymentStatus = strings.ToUpper(strings.TrimSpace(*req.EmploymentStatus))
	}

	profile, err := s.repo.GetProfile(ctx, orgID, id)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if profile == nil {
		profile = &models.EmployeeProfile{
			OrganizationID: orgID,
			EmployeeID:     emp.ID,
		}
	}

	if req.DateOfBirth != nil {
		if strings.TrimSpace(*req.DateOfBirth) == "" {
			profile.DateOfBirth = nil
		} else {
			d, err := mapper.ParseDate(*req.DateOfBirth)
			if err != nil {
				validationIssues = append(validationIssues, apperrors.FieldIssue{Field: "dateOfBirth", Message: "Invalid date format, expected YYYY-MM-DD."})
			} else {
				profile.DateOfBirth = d
			}
		}
	}
	if req.Gender != nil {
		profile.Gender = req.Gender
	}
	if req.Nationality != nil {
		profile.Nationality = req.Nationality
	}
	if req.MaritalStatus != nil {
		profile.MaritalStatus = req.MaritalStatus
	}
	if req.Address != nil {
		profile.Address = req.Address
	}
	if req.EmergencyContact != nil {
		profile.EmergencyContact = req.EmergencyContact
	}

	if len(validationIssues) > 0 {
		return nil, apperrors.ValidationFailed(validationIssues)
	}

	if err := s.validateOrgReferences(ctx, orgID, req.BranchID, req.DepartmentID, req.PositionID, req.RoleID); err != nil {
		return nil, err
	}

	var fallbackHash string
	if req.RoleID != nil && *req.RoleID != "" {
		tempPass, passErr := generateTemporaryPassword()
		if passErr != nil {
			return nil, apperrors.Internal()
		}
		hash, hashErr := security.HashPassword(tempPass)
		if hashErr != nil {
			return nil, apperrors.Internal()
		}
		fallbackHash = hash
	}

	if err := s.repo.Update(ctx, emp, profile, req.RoleID, fallbackHash); err != nil {
		return nil, apperrors.Internal()
	}

	updatedEmp, err := s.repo.FindByID(ctx, orgID, emp.ID)
	if err != nil || updatedEmp == nil {
		res := mapper.ToEmployeeResponse(emp, profile)
		return &res, nil
	}

	res := mapper.ToEmployeeResponse(updatedEmp, profile)
	return &res, nil
}

func (s *service) Delete(ctx context.Context, orgID, id string) *apperrors.Error {
	emp, err := s.repo.FindByID(ctx, orgID, id)
	if err != nil {
		return apperrors.Internal()
	}
	if emp == nil {
		return apperrors.NotFound("Employee not found.")
	}

	if err := s.repo.SoftDelete(ctx, orgID, id); err != nil {
		return apperrors.Internal()
	}
	return nil
}

func (s *service) GetPositionHistory(ctx context.Context, orgID, id string, q request.ListPositionHistoryQuery) ([]response.PositionHistoryResponse, int, int, int64, *apperrors.Error) {
	page := q.Page
	if page < 1 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	emp, err := s.repo.FindByID(ctx, orgID, id)
	if err != nil {
		return nil, page, pageSize, 0, apperrors.Internal()
	}
	if emp == nil {
		return nil, page, pageSize, 0, apperrors.NotFound("Employee not found.")
	}

	history, total, err := s.repo.ListPositionHistory(ctx, orgID, id, q)
	if err != nil {
		return nil, page, pageSize, 0, apperrors.Internal()
	}

	return mapper.ToPositionHistoryResponses(history), page, pageSize, total, nil
}

func (s *service) ChangePosition(ctx context.Context, orgID, id string, req request.ChangePositionRequest) (*response.EmployeeResponse, *apperrors.Error) {
	emp, err := s.repo.FindByID(ctx, orgID, id)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if emp == nil {
		return nil, apperrors.NotFound("Employee not found.")
	}

	effectiveDate, err := mapper.ParseDate(req.EffectiveDate)
	if err != nil {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{
			{Field: "effectiveDate", Message: "Invalid date format, expected YYYY-MM-DD."},
		})
	}

	if err := s.validateOrgReferences(ctx, orgID, nil, nil, &req.NewPositionID, nil); err != nil {
		return nil, err
	}

	history := models.EmployeePositionHistory{
		OrganizationID: orgID,
		EmployeeID:     emp.ID,
		OldPositionID:  emp.PositionID,
		NewPositionID:  req.NewPositionID,
		EffectiveDate:  *effectiveDate,
		Remarks:        req.Remarks,
	}

	if err := s.repo.AddPositionHistory(ctx, &history); err != nil {
		return nil, apperrors.Internal()
	}

	emp.PositionID = &req.NewPositionID
	if err := s.repo.Update(ctx, emp, nil, nil, ""); err != nil {
		return nil, apperrors.Internal()
	}

	updatedEmp, err := s.repo.FindByID(ctx, orgID, id)
	if err != nil || updatedEmp == nil {
		res := mapper.ToEmployeeResponse(emp, nil)
		return &res, nil
	}

	profile, _ := s.repo.GetProfile(ctx, orgID, id)
	res := mapper.ToEmployeeResponse(updatedEmp, profile)
	return &res, nil
}

func (s *service) GetSummary(ctx context.Context, orgID, branchID string) (*response.EmployeeSummaryResponse, *apperrors.Error) {
	trimmedBranchID := strings.TrimSpace(branchID)
	if trimmedBranchID != "" {
		ok, err := s.repo.ValidateBranch(ctx, orgID, trimmedBranchID)
		if err != nil {
			return nil, apperrors.Internal()
		}
		if !ok {
			return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{
				{Field: "branchId", Message: "Selected branch was not found in this organization or is inactive."},
			})
		}
	}

	res, err := s.repo.GetSummary(ctx, orgID, trimmedBranchID)
	if err != nil {
		return nil, apperrors.Internal()
	}
	return res, nil
}

func (s *service) validateOrgReferences(ctx context.Context, orgID string, branchID, departmentID, positionID, roleID *string) *apperrors.Error {
	var issues []apperrors.FieldIssue
	if branchID != nil && strings.TrimSpace(*branchID) != "" {
		ok, err := s.repo.ValidateBranch(ctx, orgID, strings.TrimSpace(*branchID))
		if err != nil {
			return apperrors.Internal()
		}
		if !ok {
			issues = append(issues, apperrors.FieldIssue{Field: "branchId", Message: "Selected branch was not found in this organization or is inactive."})
		}
	}
	if departmentID != nil && strings.TrimSpace(*departmentID) != "" {
		ok, err := s.repo.ValidateDepartment(ctx, orgID, strings.TrimSpace(*departmentID))
		if err != nil {
			return apperrors.Internal()
		}
		if !ok {
			issues = append(issues, apperrors.FieldIssue{Field: "departmentId", Message: "Selected department was not found in this organization or is inactive."})
		}
	}
	if positionID != nil && strings.TrimSpace(*positionID) != "" {
		ok, err := s.repo.ValidatePosition(ctx, orgID, strings.TrimSpace(*positionID))
		if err != nil {
			return apperrors.Internal()
		}
		if !ok {
			issues = append(issues, apperrors.FieldIssue{Field: "positionId", Message: "Selected position was not found in this organization or is inactive."})
		}
	}
	if roleID != nil && strings.TrimSpace(*roleID) != "" {
		ok, err := s.repo.ValidateRole(ctx, orgID, strings.TrimSpace(*roleID))
		if err != nil {
			return apperrors.Internal()
		}
		if !ok {
			issues = append(issues, apperrors.FieldIssue{Field: "roleId", Message: "Selected role is not available in this organization."})
		}
	}
	if len(issues) > 0 {
		return apperrors.ValidationFailed(issues)
	}
	return nil
}

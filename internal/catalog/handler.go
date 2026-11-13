package catalog

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/xD1111111/Gradewave/internal/middleware"
	"github.com/xD1111111/Gradewave/internal/validator"
)

type Handler struct {
	repository *SqlcRepository
}

func NewHandler(repository *SqlcRepository) *Handler {
	return new(Handler{repository: repository})
}

type GroupRequest struct {
	Code string `json:"code" mod:"trim,ucase" validate:"catalog_code" message:"has an invalid format"`
}

type CreateStudentRequest struct {
	GroupID       int64  `json:"group_id" validate:"gt=0" message:"must be positive"`
	StudentNumber string `json:"student_number" mod:"trim,ucase" validate:"catalog_code" message:"has an invalid format"`
	FullName      string `json:"full_name" mod:"trim" validate:"plain_text" message:"must contain non-blank text without NUL characters"`
}

type UpdateStudentRequest struct {
	GroupID       *int64  `json:"group_id" validate:"omitempty,gt=0" message:"must be positive"`
	StudentNumber *string `json:"student_number" mod:"trim,ucase" validate:"omitempty,catalog_code" message:"has an invalid format"`
	FullName      *string `json:"full_name" mod:"trim" validate:"omitempty,plain_text" message:"must contain non-blank text without NUL characters"`
}

type CreateTeacherRequest struct {
	FullName string `json:"full_name" mod:"trim" validate:"plain_text" message:"must contain non-blank text without NUL characters"`
	Email    string `json:"email" mod:"trim,lcase" validate:"catalog_email" message:"must be an email address"`
}

type UpdateTeacherRequest struct {
	FullName *string `json:"full_name" mod:"trim" validate:"omitempty,plain_text" message:"must contain non-blank text without NUL characters"`
	Email    *string `json:"email" mod:"trim,lcase" validate:"omitempty,catalog_email" message:"must be an email address"`
}

type CreateCourseRequest struct {
	Code  string `json:"code" mod:"trim,ucase" validate:"catalog_code" message:"has an invalid format"`
	Title string `json:"title" mod:"trim" validate:"plain_text" message:"must contain non-blank text without NUL characters"`
}

type UpdateCourseRequest struct {
	Code  *string `json:"code" mod:"trim,ucase" validate:"omitempty,catalog_code" message:"has an invalid format"`
	Title *string `json:"title" mod:"trim" validate:"omitempty,plain_text" message:"must contain non-blank text without NUL characters"`
}

type GroupResponse struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
}

type StudentResponse struct {
	ID            int64  `json:"id"`
	GroupID       int64  `json:"group_id"`
	StudentNumber string `json:"student_number"`
	FullName      string `json:"full_name"`
}

type TeacherResponse struct {
	ID       int64  `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
}

type CourseResponse struct {
	ID    int64  `json:"id"`
	Code  string `json:"code"`
	Title string `json:"title"`
}

func (h *Handler) ListGroups(c fiber.Ctx) error {
	groups, err := h.repository.ListGroups(c.Context())
	if err != nil {
		return fmt.Errorf("listing groups: %w", err)
	}
	response := make([]GroupResponse, len(groups))
	for i, group := range groups {
		response[i] = GroupResponse(group)
	}
	return c.Status(http.StatusOK).JSON(response)
}

func (h *Handler) CreateGroup(c fiber.Ctx) error {
	request := new(GroupRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	group, err := h.repository.CreateGroup(c.Context(), request.Code)
	if err != nil {
		return catalogError("creating group", err)
	}
	return c.Status(http.StatusCreated).JSON(GroupResponse(group))
}

func (h *Handler) UpdateGroup(c fiber.Ctx) error {
	id, err := recordID(c)
	if err != nil {
		return err
	}
	request := new(GroupRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	group, err := h.repository.UpdateGroup(c.Context(), id, request.Code)
	if err != nil {
		return catalogError("updating group", err)
	}
	return c.Status(http.StatusOK).JSON(GroupResponse(group))
}

func (h *Handler) ListStudents(c fiber.Ctx) error {
	students, err := h.repository.ListStudents(c.Context())
	if err != nil {
		return fmt.Errorf("listing students: %w", err)
	}
	response := make([]StudentResponse, len(students))
	for i, student := range students {
		response[i] = StudentResponse(student)
	}
	return c.Status(http.StatusOK).JSON(response)
}

func (h *Handler) CreateStudent(c fiber.Ctx) error {
	request := new(CreateStudentRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	student, err := h.repository.CreateStudent(c.Context(), request.GroupID, request.StudentNumber, request.FullName)
	if err != nil {
		return catalogError("creating student", err)
	}
	return c.Status(http.StatusCreated).JSON(StudentResponse(student))
}

func (h *Handler) UpdateStudent(c fiber.Ctx) error {
	id, err := recordID(c)
	if err != nil {
		return err
	}
	request := new(UpdateStudentRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	if request.GroupID == nil && request.StudentNumber == nil && request.FullName == nil {
		return fiber.NewError(http.StatusBadRequest, "no fields to update")
	}
	student, err := h.repository.UpdateStudent(c.Context(), id, request.GroupID, request.StudentNumber, request.FullName)
	if err != nil {
		return catalogError("updating student", err)
	}
	return c.Status(http.StatusOK).JSON(StudentResponse(student))
}

func (h *Handler) ListTeachers(c fiber.Ctx) error {
	teachers, err := h.repository.ListTeachers(c.Context())
	if err != nil {
		return fmt.Errorf("listing teachers: %w", err)
	}
	response := make([]TeacherResponse, len(teachers))
	for i, teacher := range teachers {
		response[i] = TeacherResponse(teacher)
	}
	return c.Status(http.StatusOK).JSON(response)
}

func (h *Handler) CreateTeacher(c fiber.Ctx) error {
	request := new(CreateTeacherRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	teacher, err := h.repository.CreateTeacher(c.Context(), request.FullName, request.Email)
	if err != nil {
		return catalogError("creating teacher", err)
	}
	return c.Status(http.StatusCreated).JSON(TeacherResponse(teacher))
}

func (h *Handler) UpdateTeacher(c fiber.Ctx) error {
	id, err := recordID(c)
	if err != nil {
		return err
	}
	request := new(UpdateTeacherRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	if request.FullName == nil && request.Email == nil {
		return fiber.NewError(http.StatusBadRequest, "no fields to update")
	}
	teacher, err := h.repository.UpdateTeacher(c.Context(), id, request.FullName, request.Email)
	if err != nil {
		return catalogError("updating teacher", err)
	}
	return c.Status(http.StatusOK).JSON(TeacherResponse(teacher))
}

func (h *Handler) ListCourses(c fiber.Ctx) error {
	courses, err := h.repository.ListCourses(c.Context())
	if err != nil {
		return fmt.Errorf("listing courses: %w", err)
	}
	response := make([]CourseResponse, len(courses))
	for i, course := range courses {
		response[i] = CourseResponse(course)
	}
	return c.Status(http.StatusOK).JSON(response)
}

func (h *Handler) CreateCourse(c fiber.Ctx) error {
	request := new(CreateCourseRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	course, err := h.repository.CreateCourse(c.Context(), request.Code, request.Title)
	if err != nil {
		return catalogError("creating course", err)
	}
	return c.Status(http.StatusCreated).JSON(CourseResponse(course))
}

func (h *Handler) UpdateCourse(c fiber.Ctx) error {
	id, err := recordID(c)
	if err != nil {
		return err
	}
	request := new(UpdateCourseRequest)
	if err := c.Bind().JSON(request); err != nil {
		return err
	}
	if request.Code == nil && request.Title == nil {
		return fiber.NewError(http.StatusBadRequest, "no fields to update")
	}
	course, err := h.repository.UpdateCourse(c.Context(), id, request.Code, request.Title)
	if err != nil {
		return catalogError("updating course", err)
	}
	return c.Status(http.StatusOK).JSON(CourseResponse(course))
}

func recordID(c fiber.Ctx) (int64, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, invalidField("id", "must be positive")
	}
	return id, nil
}

func invalidField(field, message string) error {
	return new(validator.ValidationError{Fields: map[string][]string{field: {message}}})
}

func catalogError(operation string, err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return new(middleware.AppError{StatusCode: http.StatusNotFound, Code: "not_found", Message: ErrNotFound.Error()})
	case errors.Is(err, ErrDuplicate):
		return new(middleware.AppError{StatusCode: http.StatusConflict, Code: "duplicate_record", Message: ErrDuplicate.Error()})
	case errors.Is(err, ErrReferenceNotFound):
		return new(middleware.AppError{StatusCode: http.StatusBadRequest, Code: "reference_not_found", Message: ErrReferenceNotFound.Error()})
	case errors.Is(err, ErrInvalidRecord):
		return new(middleware.AppError{StatusCode: http.StatusBadRequest, Code: "invalid_record", Message: ErrInvalidRecord.Error()})
	case errors.Is(err, ErrStudentAlreadyEnrolled):
		return new(middleware.AppError{StatusCode: http.StatusConflict, Code: "student_already_enrolled", Message: ErrStudentAlreadyEnrolled.Error()})
	default:
		return fmt.Errorf("%s: %w", operation, err)
	}
}

package handlers

import (
	"net/http"

	"promanag/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProjectHandler struct{ DB *gorm.DB }

func NewProjectHandler(db *gorm.DB) *ProjectHandler {
	return &ProjectHandler{DB: db}
}

func (h *ProjectHandler) GetAllProjects(c *gin.Context) {
	var projects []models.Project
	h.DB.Find(&projects)
	c.JSON(http.StatusOK, projects)
}

func (h *ProjectHandler) CreateProject(c *gin.Context) {
	var project models.Project
	if err := c.ShouldBindJSON(&project); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.DB.Create(&project)
	c.JSON(http.StatusCreated, project)
}

func (h *ProjectHandler) GetProjectByID(c *gin.Context) {
	id := c.Param("id")
	var project models.Project
	if err := h.DB.First(&project, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		return
	}
	c.JSON(http.StatusOK, project)
}

func (h *ProjectHandler) UpdateProject(c *gin.Context) {
	id := c.Param("id")
	var project models.Project
	if err := h.DB.First(&project, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		return
	}
	if err := c.ShouldBindJSON(&project); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.DB.Save(&project)
	c.JSON(http.StatusOK, project)
}

func (h *ProjectHandler) DeleteProject(c *gin.Context) {
	id := c.Param("id")
	h.DB.Delete(&models.Project{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Project deleted"})
}

func (h *ProjectHandler) GetProjectTasks(c *gin.Context) {
	id := c.Param("id")
	var tasks []models.Task
	h.DB.Where("project_id = ?", id).Find(&tasks)
	c.JSON(http.StatusOK, tasks)
}

func (h *ProjectHandler) SearchProjects(c *gin.Context) {
	title := c.Query("title")
	manager := c.Query("manager")

	var projects []models.Project
	query := h.DB

	if title != "" {
		query = query.Where("title ILIKE ?", "%"+title+"%")
	}
	if manager != "" {
		query = query.Where("manager_id = ?", manager)
	}

	query.Find(&projects)
	c.JSON(http.StatusOK, projects)
}

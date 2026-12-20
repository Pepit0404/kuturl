package controllers

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"kuturl/app"
	"kuturl/models"
	"log"
	"math/big"
	"net/http"

	"github.com/gin-gonic/gin"
)

const characters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ123456789"
const SHORTER_URL_LENTH = 5

func generateShorterUrl(n int) string {
	shorter := make([]byte, n)
	for i := range shorter {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(characters))))
		if err != nil {
			return ""
		}
		shorter[i] = characters[idx.Int64()]

	}

	return string(shorter)
}

type URLController interface {
	GetOriginalURL(c *gin.Context) (int, any)
	CreateShortURL(c *gin.Context) (int, any)
}

func NewURLController(app *app.App) URLController {
	return &Controller{app: app}
}

func (ctrl *Controller) GetOriginalURL(c *gin.Context) (int, any) {
	shortURL := c.Param("short")
	if shortURL == "" {
		return http.StatusBadRequest, "Short URL parameter is missing"
	}

	originalURL, err := ctrl.app.Services.URLService.GetOriginalURL(shortURL)
	if err != nil {
		return http.StatusNotFound, err.Error()
	}

	if originalURL == nil {
		return http.StatusBadRequest, "There is no link using : " + shortURL
	}

	log.Default().Println("Original URL found:", originalURL.LongURL)
	return http.StatusOK, originalURL
}

func (ctrl *Controller) CreateShortURL(c *gin.Context) (int, any) {
	var requestData models.URL

	if err := c.ShouldBindJSON(&requestData); err != nil {
		return http.StatusBadRequest, err.Error()
	}

	if requestData.LongURL == "" {
		return http.StatusBadRequest, "Original URL parameter is missing"
	}

	requestData.CountUse = 0

	var shorterURL string
	if requestData.ShortURL == "" {
		shorterURL = generateShorterUrl(SHORTER_URL_LENTH)
	} else {
		shorterURL = requestData.ShortURL

		if result, bad := ctrl.app.Services.URLService.CheckShortURL(shorterURL); !result {
			return http.StatusBadRequest, fmt.Sprintf(`"%s" isn't allowed in desired link`, bad)
		}
	}

	for {
		if shorterURL != "" {
			_, err := ctrl.app.Services.URLService.GetOriginalURL(shorterURL)
			if err == sql.ErrNoRows {
				break
			}
			if err != nil {
				return http.StatusInternalServerError, err
			}
			if requestData.ShortURL != "" {
				return http.StatusConflict, "Short URL already exists"
			}
		}
		shorterURL = generateShorterUrl(SHORTER_URL_LENTH)
	}

	requestData.ShortURL = shorterURL

	// Short URL does not exist, proceed to create
	createdURL, err := ctrl.app.Services.URLService.CreateShortURL(&requestData)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusCreated, createdURL
}

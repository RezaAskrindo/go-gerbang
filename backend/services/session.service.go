package services

import (
	"errors"
	"fmt"
	"strings"

	"go-gerbang/handlers"
	"go-gerbang/middleware"
	"go-gerbang/models"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func LogoutWeb(c fiber.Ctx) error {
	domain := c.Query("domain")
	if domain == "" {
		return handlers.UnprocessableEntityErrorResponse(c, fmt.Errorf("need domain params"))
	}
	defer middleware.ClearAuthCookies(c, domain)

	currSession, err := middleware.SessionStore.Get(c)
	if err == nil {
		_ = currSession.Destroy()
		currSession.Release()
	}

	token := c.Get("Authorization")
	if token == "" {
		token = c.Cookies(middleware.CookieRefreshJWT)
	}
	token = strings.TrimPrefix(token, "Bearer ")

	if token == "" {
		return handlers.UnauthorizedErrorResponse(c, fmt.Errorf("missing refresh token"))
	}

	if token != "" {
		if user, err := middleware.Verify(token, "refresh"); err == nil &&
			user.Jti != nil && *user.Jti != "" && !handlers.IsTokenBlacklisted(*user.Jti) {
			_ = handlers.BlacklistToken(*user.Jti)
		}
	}

	if redirectUrl := c.Query("redirectUrl"); redirectUrl != "" {
		return c.Redirect().To(redirectUrl)
	}
	return handlers.SuccessResponse(c, true, "success logout", currSession, nil)
}

func AuthByJWT(c fiber.Ctx) error {
	AuthKey := c.Params("token")
	url := c.Query("url")

	if url == "" {
		return handlers.UnauthorizedErrorResponse(c, fmt.Errorf("need url params"))
	}

	user := new(models.User)

	// err := models.FindUserByAuthKey(user, AuthKey).Error
	err := models.FindUser(user, "auth_key = ?", AuthKey).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return handlers.NotFoundErrorResponse(c, fmt.Errorf("auth key is not found"))
	}

	currSession, err := middleware.SessionStore.Get(c)
	if err != nil {
		return handlers.InternalServerErrorResponse(c, err)
	}
	defer currSession.Save()

	err = currSession.Regenerate()
	if err != nil {
		return handlers.InternalServerErrorResponse(c, err)
	}

	userSession := currSession.Get("User")

	if userSession == nil {
		currSession.Set(middleware.UserId, user.IdAccount)
		currSession.Set(middleware.AuthKey, user.AuthKey)
		currSession.Set(middleware.Username, user.Username)

		err := currSession.Save()
		if err != nil {
			return handlers.InternalServerErrorResponse(c, err)
		}
	}

	redirectUrl := c.Query("redirectUrl")
	if redirectUrl != "" {
		return c.Redirect().To(redirectUrl)
	}

	return handlers.SuccessResponse(c, true, "current session", userSession, nil)
}

func GetSessionJWT(c fiber.Ctx) error {
	data := new(models.UserData)
	userData, ok := c.Locals("user").(*models.UserData)
	if ok {
		data = userData
	} else {
		data = nil
	}

	return handlers.SuccessResponse(c, true, "Success Get JWT", data, nil)
}

func GetSession(c fiber.Ctx) error {
	currSession, err := middleware.SessionStore.Get(c)
	if err != nil {
		return handlers.UnauthorizedErrorResponse(c, err)
	}

	if len(currSession.Keys()) > 0 {

		userId, ok := currSession.Get(middleware.UserId).(string)
		if !ok {
			return handlers.UnauthorizedErrorResponse(c, fmt.Errorf("session userId is null"))
		}
		authKey, _ := currSession.Get(middleware.AuthKey).(string)
		username, _ := currSession.Get(middleware.Username).(string)
		fullName, _ := currSession.Get(middleware.FullName).(string)

		data := new(models.UserData)
		data = &models.UserData{
			IdAccount: userId,
			AuthKey:   authKey,
			Username:  username,
			FullName:  fullName,
		}

		return handlers.SuccessResponse(c, true, "success get session", data, nil)
	}

	return handlers.SuccessResponse(c, true, "no session", nil, nil)
}

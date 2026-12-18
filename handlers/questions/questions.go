package questions

import (
	"errors"
	"net/http"
	"strconv"

	"app/handlers"
	"app/services"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const conversationCookieMaxAge = 30 * 24 * 60 * 60

type StoreInput struct {
	Question string `json:"question"`
	TopK     int    `json:"top_k"`
}

func (f *StoreInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Question, rule.Required),
		rule.Field(&f.TopK),
	)
}

func Store(r *web.Request) *web.Response {
	workspaceID, err := handlers.ParseID(r, "workspace")
	if err != nil {
		return handlers.Fail(http.StatusBadRequest, "bad_request", err.Error())
	}

	var form StoreInput
	if err := r.ValidateInto(&form); err != nil {
		return handlers.Fail(http.StatusBadRequest, "bad_request", err.Error())
	}

	topK := form.TopK
	if topK <= 0 {
		topK = 4
	}
	if topK > 50 {
		topK = 50
	}

	service := services.From(r)
	cookieName := service.ConversationCookie + "_" + strconv.FormatInt(workspaceID, 10)
	result, err := service.Ask.Ask(r, workspaceID, form.Question, topK, r.CookieValue(cookieName))
	if err != nil {
		switch {
		case db.IsNotFound(err):
			return handlers.Fail(http.StatusNotFound, "not_found", "workspace not found")
		case errors.Is(err, services.ErrNoChunks):
			return handlers.Fail(http.StatusBadRequest, "no_chunks", "workspace has no indexed chunks yet — upload a text file and wait for embedding to finish")
		default:
			return handlers.Fail(http.StatusInternalServerError, "rag_error", err.Error())
		}
	}

	response := handlers.OK(http.StatusOK, result)
	if result.Token != "" {
		response = response.WithCookie(&http.Cookie{
			Name:     cookieName,
			Value:    result.Token,
			Path:     "/",
			MaxAge:   conversationCookieMaxAge,
			HttpOnly: true,
			Secure:   config.From(r).App.Env == config.Production,
			SameSite: http.SameSiteLaxMode,
		})
	}

	return response
}

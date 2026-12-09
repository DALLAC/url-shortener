package redirect_service_api

import (
	"github.com/go-chi/chi/v5"
	"net"
	"net/http"
)

func (s *RedirectServiceAPI) Redirect(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")

	userIP, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		http.Error(w, "Некорректный адрес клиента", http.StatusBadRequest)
		return
	}

	checkLimit, err := s.redirectService.CheckRateLimit(r.Context(), userIP)
	if err != nil {
		http.Error(w, "Ошибка проверки лимита запросов", http.StatusServiceUnavailable)
		return
	}

	if !checkLimit {
		http.Error(w, "Превышен лимит запросов", http.StatusTooManyRequests)
		return
	}

	link, err := s.redirectService.ResolveLink(r.Context(), shortCode)

	if err != nil {
		http.Error(w, "Ссылка не найдена или неактивна", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, link.OriginalURL, http.StatusFound)
}

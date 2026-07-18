package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"tictactoe/internal/domain"

	"github.com/google/uuid"
)

type GameHandler struct {
	service domain.GameServices
}

func NewGameHandler(service domain.GameServices) *GameHandler {
	return &GameHandler{service: service}
}

func (h *GameHandler) HandlePostGame(w http.ResponseWriter, r *http.Request) {
	//Проверяем, что метод запроса именно POST
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	//Вырезаем UUID из URL пути (/game/{UUID})
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 || parts[2] == "" {
		http.Error(w, "Missing or invalid game ID", http.StatusBadRequest)
		return
	}
	gameIDStr := parts[2]

	// Проверяем валидность самого UUID строки
	parsedUUID, err := uuid.Parse(gameIDStr)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Invalid UUID format"})
		return
	}

	//Читаем и декодируем JSON, присланный пользователем
	var req GameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON body"})
		return
	}

	// Переводим пришедший запрос в доменную модель
	newGameTurn, err := ToDomain(gameIDStr, &req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	ctx := r.Context()

	//Пытаемся достать из репозитория состояние игры ДО этого хода
	oldGame, err := h.service.GetGame(ctx, gameIDStr)
	if err != nil {
		// Если игры еще нет в sync.Map, значит это самый первый ход в этой сессии.
		// Создаем пустую доску для сравнения.
		oldGame = &domain.Game{
			ID:    parsedUUID,
			Board: domain.Board{},
		}
	}

	//Валидируем ход пользователя (проверяем, что он не перетер чужие ходы)[span_2](start_span)[span_2](end_span)
	if err := h.service.ValidateMove(ctx, oldGame, newGameTurn); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	var winnerStatus string

	//Проверяем, не выиграл ли игрок (или не наступила ли ничья) своим ходом[span_3](start_span)[span_3](end_span)
	status, ended := h.service.CheckGameStatus(newGameTurn.Board)

	if !ended {
		// Если игра продолжается, запускаем Минимакс для хода компьютера[span_4](start_span)[span_4](end_span)
		newGameTurn, err = h.service.CalculateNextMove(ctx, newGameTurn)
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		//Проверяем статус игры заново после хода компьютера[span_5](start_span)[span_5](end_span)
		status, ended = h.service.CheckGameStatus(newGameTurn.Board)
	}

	// Определяем текстовый статус для ответа фронтенду, если игра завершена
	if ended {
		switch status {
		case 1:
			winnerStatus = "player"
		case 2:
			winnerStatus = "computer"
		case 3:
			winnerStatus = "draw"
		}
	}

	// Превращаем доменный объект обратно в Web-Response структуру
	response := FromDomain(newGameTurn, winnerStatus)

	//Отправляем JSON клиенту
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

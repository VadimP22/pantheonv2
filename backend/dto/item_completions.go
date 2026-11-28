// Package dto содержит DTO (Data Transfer Objects) для HTTP API.
// Пакет глобальный (плоский): один файл на ресурс, что удобно для генерации
// типов (tygo). Каждый DTO назван по правилу <Имя>DTO.
package dto

// ItemCompletionInputDTO — тело запроса POST /api/itemcompletions:
// подстрока поиска (item_name или item_id, регистр не важен) и максимум вариантов.
type ItemCompletionInputDTO struct {
	Query string `json:"query"`
	Limit int    `json:"limit"`
}

// ItemCompletionDTO — ответ автодополнения: канонические item_id в порядке
// ранжирования (сначала совпадения по имени, затем по item_id) и их количество.
type ItemCompletionDTO struct {
	Items []string `json:"items"`
	Count int      `json:"count"`
}

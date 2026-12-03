package dto

// ParticipantCountDTO — количество участников задачи в ответах API.
type ParticipantCountDTO struct {
	Count int64 `json:"count"`
}

// ParticipantStatusDTO — признак участия текущего пользователя в задаче.
type ParticipantStatusDTO struct {
	IsParticipant bool `json:"is_participant"`
}

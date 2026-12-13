package dto

type ParticipantCountDTO struct {
	Count int64 `json:"count"`
}

type ParticipantStatusDTO struct {
	IsParticipant bool `json:"is_participant"`
}

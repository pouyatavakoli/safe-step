package models

// All returns all model types registered for auto-migration, in the order:
// account models, content models, admin models.
func All() []any {
	return append(append(accountModels(), contentModels()...), adminModels()...)
}

func accountModels() []any {
	return []any{
		&User{},
		&City{},
		&UserCity{},
		&UserToken{},
		&Session{},
		&Neighborhood{},
		&NeighborhoodScore{},
		&Notification{},
	}
}
func contentModels() []any {
	return []any{
		&Content{},
		&ContentVote{},
		&Aspect{},
		&ReviewAspect{},
		&Image{},
		&AspectScore{},
		&Cat{},
		&CatPrice{},
		&CatEvent{},
		&Donation{},
	}
}
func adminModels() []any {
	return []any{
		&Permission{},
		&AdminGrant{},
		&AdminApplication{},
		&Ban{},
		&Report{},
		&ModerationAction{},
		&ScoringSetting{},
	}
}

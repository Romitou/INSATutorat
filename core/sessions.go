package core

import "time"

// MaxSessionDuration est la durée maximale d'une heure déclarée ou d'une séance de tutorat.
// À garder synchronisée avec TutorHourModal.vue et TutorLessonModal.vue côté client.
const MaxSessionDuration = 90 * time.Minute

// IsValidSessionPeriod vérifie que la fin suit le début et que la durée maximale est respectée.
func IsValidSessionPeriod(start time.Time, end time.Time) bool {
	return end.After(start) && end.Sub(start) <= MaxSessionDuration
}

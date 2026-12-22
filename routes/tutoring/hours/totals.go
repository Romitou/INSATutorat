package hours

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/romitou/insatutorat/apierrors"
	"github.com/romitou/insatutorat/database/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// lockTutorSubject verrouille la ligne du tutorSubject jusqu'à la fin de la transaction.
// Toute écriture d'heure doit commencer par ce verrou : les requêtes concurrentes sur un même
// tutorat sont ainsi traitées l'une après l'autre, et les totaux restent cohérents.
func lockTutorSubject(tx *gorm.DB, tutorSubjectId string) (models.TutorSubject, error) {
	var tutorSubject models.TutorSubject
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", tutorSubjectId).
		First(&tutorSubject).Error
	return tutorSubject, err
}

// addToTotals ajoute delta (éventuellement négatif) aux totaux du tutoré et du tuteur.
// L'incrément est fait en SQL et ne touche que total_hours, contrairement à un Save()
// qui réécrirait toute la ligne avec des valeurs potentiellement périmées.
func addToTotals(tx *gorm.DB, tutorSubjectID uint, tuteeID uint, delta float64) error {
	if err := tx.Model(&models.TuteeRegistration{}).
		Where("tutee_id = ?", tuteeID).
		Where("tutor_subject_id = ?", tutorSubjectID).
		Update("total_hours", gorm.Expr("total_hours + ?", delta)).Error; err != nil {
		return err
	}

	return tx.Model(&models.TutorSubject{}).
		Where("id = ?", tutorSubjectID).
		Update("total_hours", gorm.Expr("total_hours + ?", delta)).Error
}

// handleTxError traduit l'erreur renvoyée par une transaction en erreur d'API.
func handleTxError(c *gin.Context, err error) {
	var publicError apierrors.PublicError
	switch {
	case errors.As(err, &publicError):
		_ = c.Error(publicError)
	case errors.Is(err, gorm.ErrRecordNotFound):
		_ = c.Error(apierrors.NotFound)
	default:
		apierrors.DatabaseError(c, err)
	}
}

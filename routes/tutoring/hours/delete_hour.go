package hours

import (
	"github.com/gin-gonic/gin"
	"github.com/romitou/insatutorat/apierrors"
	"github.com/romitou/insatutorat/database"
	"github.com/romitou/insatutorat/database/models"
	"gorm.io/gorm"
	"net/http"
)

func DeleteHour() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(models.User)

		tutorSubjectId := c.Param("tutorSubjectId")
		if tutorSubjectId == "" {
			_ = c.Error(apierrors.BadRequest)
			return
		}

		hourId := c.Param("hourId")
		if hourId == "" {
			_ = c.Error(apierrors.BadRequest)
			return
		}

		err := database.Get().Transaction(func(tx *gorm.DB) error {
			tutorSubject, err := lockTutorSubject(tx, tutorSubjectId)
			if err != nil {
				return err
			}

			var hour models.TutorHour
			if err = tx.
				Where("id = ?", hourId).
				Where("tutor_subject_id = ?", tutorSubject.ID).
				First(&hour).Error; err != nil {
				return err
			}

			// on autorise seulement les admins et le tutoré à supprimer l'heure
			if !user.IsAdmin && hour.TuteeID != user.ID {
				return apierrors.Forbidden
			}

			if err = tx.Delete(&hour).Error; err != nil {
				return err
			}

			duration := hour.EndDate.Sub(hour.StartDate).Hours()
			return addToTotals(tx, tutorSubject.ID, hour.TuteeID, -duration)
		})
		if err != nil {
			handleTxError(c, err)
			return
		}

		c.Status(http.StatusOK)
	}
}

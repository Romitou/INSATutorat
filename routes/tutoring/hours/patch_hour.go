package hours

import (
	"github.com/gin-gonic/gin"
	"github.com/romitou/insatutorat/apierrors"
	"github.com/romitou/insatutorat/core"
	"github.com/romitou/insatutorat/database"
	"github.com/romitou/insatutorat/database/models"
	"gorm.io/gorm"
	"net/http"
	"time"
)

type patchHourJson struct {
	ID        uint   `json:"id" binding:"required"`
	StartDate string `json:"startDate" binding:"required"`
	EndDate   string `json:"endDate" binding:"required"`
}

func PatchHour() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(models.User)

		var input patchHourJson
		if err := c.ShouldBindJSON(&input); err != nil {
			_ = c.Error(err)
			return
		}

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

		parsedStartDate, err := time.Parse("2006-01-02T15:04:05.000-07:00", input.StartDate)
		if err != nil {
			_ = c.Error(err)
			return
		}

		parsedEndDate, err := time.Parse("2006-01-02T15:04:05.000-07:00", input.EndDate)
		if err != nil {
			_ = c.Error(err)
			return
		}

		if !core.IsValidSessionPeriod(parsedStartDate, parsedEndDate) {
			_ = c.Error(apierrors.InvalidDuration)
			return
		}

		var hour models.TutorHour
		err = database.Get().Transaction(func(tx *gorm.DB) error {
			tutorSubject, err := lockTutorSubject(tx, tutorSubjectId)
			if err != nil {
				return err
			}

			if err = tx.
				Where("id = ?", hourId).
				Where("tutor_subject_id = ?", tutorSubject.ID).
				First(&hour).Error; err != nil {
				return err
			}

			// on autorise seulement les admins et le tutoré à modifier l'heure
			if !user.IsAdmin && hour.TuteeID != user.ID {
				return apierrors.Forbidden
			}

			// on calculera un delta de temps pour mettre à jour le nombre d'heures,
			// on stocke donc la durée originale avant de la modifier
			originalDuration := hour.EndDate.Sub(hour.StartDate).Hours()

			hour.StartDate = parsedStartDate
			hour.EndDate = parsedEndDate

			if err = tx.Save(&hour).Error; err != nil {
				return err
			}

			newDuration := hour.EndDate.Sub(hour.StartDate).Hours()
			return addToTotals(tx, tutorSubject.ID, hour.TuteeID, newDuration-originalDuration)
		})
		if err != nil {
			handleTxError(c, err)
			return
		}

		c.JSON(http.StatusOK, hour)
	}
}

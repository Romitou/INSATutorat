package hours

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/romitou/insatutorat/apierrors"
	"github.com/romitou/insatutorat/core"
	"github.com/romitou/insatutorat/database"
	"github.com/romitou/insatutorat/database/models"
	"gorm.io/gorm"
	"net/http"
	"time"
)

type postHourJson struct {
	TuteeId   uint   `json:"tuteeId" binding:"required"`
	StartDate string `json:"startDate" binding:"required"`
	EndDate   string `json:"endDate" binding:"required"`
}

func PostHour() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(models.User)

		var input postHourJson
		if err := c.ShouldBindJSON(&input); err != nil {
			_ = c.Error(err)
			return
		}

		tutorSubjectId := c.Param("tutorSubjectId")
		if tutorSubjectId == "" {
			_ = c.Error(apierrors.BadRequest)
			return
		}

		// on autorise uniquement le tutoré et les admins (le tuteur ne peut plus saisir les heures)
		if !user.IsAdmin && input.TuteeId != user.ID {
			_ = c.Error(apierrors.Forbidden)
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

			// le tutoré doit être affecté à ce tutorat
			var tuteeReg models.TuteeRegistration
			if err = tx.
				Where("tutee_id = ?", input.TuteeId).
				Where("tutor_subject_id = ?", tutorSubject.ID).
				First(&tuteeReg).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) && !user.IsAdmin {
					return apierrors.Forbidden
				}
				return err
			}

			hour = models.TutorHour{
				TutorSubjectID: tutorSubject.ID,
				TuteeID:        input.TuteeId,
				StartDate:      parsedStartDate,
				EndDate:        parsedEndDate,
			}
			if err = tx.Create(&hour).Error; err != nil {
				return err
			}

			return addToTotals(tx, tutorSubject.ID, input.TuteeId, hour.EndDate.Sub(hour.StartDate).Hours())
		})
		if err != nil {
			handleTxError(c, err)
			return
		}

		c.JSON(http.StatusOK, hour)
	}
}

package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/romitou/insatutorat/core"
	"github.com/romitou/insatutorat/database"
	"github.com/romitou/insatutorat/middlewares"
	"github.com/romitou/insatutorat/routes/admin"
	adminCampaign "github.com/romitou/insatutorat/routes/admin/campaign"
	"github.com/romitou/insatutorat/routes/assignments"
	"github.com/romitou/insatutorat/routes/auth"
	"github.com/romitou/insatutorat/routes/campaign"
	"github.com/romitou/insatutorat/routes/campaign/agenda"
	"github.com/romitou/insatutorat/routes/campaign/availabilities"
	"github.com/romitou/insatutorat/routes/campaign/tutee"
	"github.com/romitou/insatutorat/routes/campaign/tutor"
	"github.com/romitou/insatutorat/routes/tutoring"
	"github.com/romitou/insatutorat/routes/tutoring/hours"
	"github.com/romitou/insatutorat/routes/tutoring/lessons"
)

func main() {
	// permets de charger le fichier .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error loading .env file")
	}

	// connexion au client mail
	core.SetupMailer()
	// connexion à la base de données
	database.Connect()
	// rappels automatiques par email aux tuteurs n'ayant déclaré aucune heure
	core.StartHourReminderScheduler()

	// middlewares étant utilisés dans certaines routes
	corsMiddleware := middlewares.CorsHandler()
	errorsMiddleware := middlewares.ErrorHandler()
	csrfMiddleware := middlewares.CsrfHandler()
	sessionMiddleware := middlewares.SessionHandler()
	userMiddleware := middlewares.UserHandler()
	adminMiddleware := middlewares.AdminHandler()

	// définition du routeur principal
	router := gin.Default()

	// utilisation des middlewares généraux
	router.Use(errorsMiddleware)
	router.Use(corsMiddleware)
	router.Use(csrfMiddleware)
	router.Use(sessionMiddleware)

	// logique d'authentification
	authRouter := router.Group("/auth")
	{
		if os.Getenv("AUTH_METHOD") == "MAGIC_LINK" {
			authRouter.POST("/login", auth.Login())
			authRouter.POST("/send-link", auth.SendLink())
		} else {
			authRouter.POST("/validate", auth.Validate())
		}

		authRouter.GET("/config", auth.GetConfig())
		authRouter.GET("/self", userMiddleware, auth.Self())
		authRouter.POST("/logout", auth.Logout())
	}

	// récapitulatifs des affectations (page principale)
	assignmentsRouter := router.Group("/assignments", userMiddleware)
	{
		assignmentsRouter.GET("/tutee", assignments.TuteeAssignments())
		assignmentsRouter.GET("/tutor", assignments.TutorAssignments())
	}

	// routes des campagnes de tutorat
	campaignRouter := router.Group("/campaign/:campaignId", userMiddleware)
	{
		campaignRouter.GET("/agenda", agenda.OverviewAgenda())

		campaignRouter.GET("/availabilities", availabilities.GetAvailabilities())
		campaignRouter.POST("/availabilities", availabilities.PostAvailabilities())

		campaignRouter.GET("/subjects", campaign.Subjects())

		tuteeRouter := campaignRouter.Group("/tutee")
		{
			tuteeRouter.GET("/registrations", tutee.GetRegistrations())
			tuteeRouter.POST("/registrations", tutee.PostRegistrations())
		}

		tutorRouter := campaignRouter.Group("/tutor")
		{
			tutorRouter.GET("/registrations", tutor.GetRegistrations())
			tutorRouter.POST("/registrations", tutor.PostRegistrations())
		}

	}

	// routes d'administration, muni du middleware admin (ordre important)
	adminRouter := router.Group("/admin", userMiddleware, adminMiddleware)
	{
		adminRouter.GET("/subjects", admin.GetSubjects())
		adminRouter.POST("/subjects", admin.PostSubject())
		adminRouter.PATCH("/subjects/:id", admin.PatchSubject())
		adminRouter.DELETE("/subjects/:id", admin.DeleteSubject())

		adminRouter.GET("/users", admin.GetUsers())
		adminRouter.PATCH("/users/:id", admin.PatchUser())
		adminRouter.POST("/users/:id/anonymize", admin.AnonymizeUser())
		adminRouter.POST("/users/anonymize-eligible", admin.AnonymizeEligibleUsers())

		adminRouter.GET("/campaigns", admin.GetCampaigns())
		adminRouter.POST("/campaigns", admin.PostCampaign())

		adminRouter.PATCH("/campaign/:campaignId", adminCampaign.PatchCampaign())
		adminRouter.POST("/campaign/:campaignId/archive", adminCampaign.ArchiveCampaign())
		adminRouter.POST("/campaign/:campaignId/unarchive", adminCampaign.UnarchiveCampaign())
		acRouter := adminRouter.Group("/campaign/:campaignId")
		{
			acRouter.GET("/overview", adminCampaign.GetCampaign())
			acRouter.GET("/users", adminCampaign.GetUsers())

			acRouter.GET("/assignments", adminCampaign.GetAssignments())
			acRouter.POST("/assignments", adminCampaign.PostAssignments())

			acRouter.DELETE("/assignments/tutor", adminCampaign.DeleteTutorAssignment())
			acRouter.DELETE("/assignments/tutee", adminCampaign.DeleteTuteeAssignment())

			acRouter.GET("/generate-assignments", adminCampaign.GenerateAssignments())
		}
	}

	// routes pour la gestion des espaces tutorat
	tutRouter := router.Group("/tutoring/:tutorSubjectId", userMiddleware)
	{
		tutRouter.GET("/summary", tutoring.GetSummary())

		// séances
		tutRouter.POST("/lessons", lessons.PostLesson())
		tutRouter.PATCH("/lesson/:lessonId", lessons.PatchLesson())
		tutRouter.DELETE("/lesson/:lessonId", lessons.DeleteLesson())

		// heures
		tutRouter.POST("/hours", hours.PostHour())
		tutRouter.PATCH("/hour/:hourId", hours.PatchHour())
		tutRouter.DELETE("/hour/:hourId", hours.DeleteHour())
	}

	// démarrage du routeur, utilise le PORT défini dans les variables d'environnement
	err = router.Run()
	if err != nil {
		log.Fatal("error starting server: ", err)
		return
	}
}

// Command seed loads deterministic demo data for local development and demos.
// It is idempotent by default: existing users/events/ticket types are left intact.
//
// Admins are intentionally NOT created here. Use `cmd/admin` for that.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/db"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/payment"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/persistence/postgres/model"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/worker"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/migrations"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/config"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/crypto"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/logger"
	"gorm.io/gorm"
)

//go:embed catalog_data.json
var catalogDataJSON []byte

const demoPassword = "Password123!"

type catalogSeedPayload struct {
	Organizers []struct {
		Key             string `json:"key"`
		Name            string `json:"name"`
		Email           string `json:"email"`
		BusinessName    string `json:"business_name"`
		Description     string `json:"description"`
		ApprovalStatus  string `json:"approval_status"`
		RejectionReason string `json:"rejection_reason"`
	} `json:"organizers"`
	Events []struct {
		OrganizerKey  string   `json:"organizer_key"`
		Title         string   `json:"title"`
		Slug          string   `json:"slug"`
		Description   string   `json:"description"`
		Category      string   `json:"category"`
		Venue         string   `json:"venue"`
		City          string   `json:"city"`
		Country       string   `json:"country"`
		LocationURL   string   `json:"location_url"`
		StartAt       string   `json:"start_at"`
		EndAt         string   `json:"end_at"`
		Timezone      string   `json:"timezone"`
		Currency      string   `json:"currency"`
		CoverFilename string   `json:"cover_filename"`
		IsFeatured    bool     `json:"is_featured"`
		IsTrending    bool     `json:"is_trending"`
		MinAge        int      `json:"min_age"`
		Tags          []string `json:"tags"`
		ShortCode     string   `json:"short_code"`
		Status        string   `json:"status"`
		TicketTypes   []struct {
			Name          string `json:"name"`
			Description   string `json:"description"`
			PriceMinor    int64  `json:"price_minor"`
			QuantityTotal int    `json:"quantity_total"`
		} `json:"ticket_types"`
	} `json:"events"`
}

func main() {
	clean := flag.Bool("clean", false, "truncate all domain tables before seeding")
	force := flag.Bool("force", false, "allow seeding when APP_ENV=production")
	imagesDir := flag.String("images-dir", "", "optional local directory containing event cover images to upload to MinIO")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Fatal: failed to load configuration: %v\n", err)
		os.Exit(1)
	}
	log := logger.Init("info", cfg.App.Env)

	if cfg.App.Env == "production" && !*force {
		log.Fatal().Msg("refusing to seed production without -force")
	}

	dbConn, err := db.ConnectPostgres(cfg.Database, cfg.App.Env)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer func() { _ = dbConn.Close() }()

	if err := db.RunMigrationsWithFS(migrations.FS, cfg.Database.URL()); err != nil {
		log.Fatal().Err(err).Msg("failed to apply migrations")
	}

	if *clean {
		if err := cleanTables(dbConn.DB); err != nil {
			log.Fatal().Err(err).Msg("failed to clean tables")
		}
		log.Info().Msg("existing domain data cleared")
	}

	ctx := context.Background()
	hash, err := crypto.HashPassword(demoPassword)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to hash demo password")
	}

	organizer, err := ensureUser(ctx, dbConn.DB, hash, "Abebe Bekele", "organizer@ticketflow.local", domain.RoleOrganizer, nil)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to seed organizer")
	}
	profileID, err := ensureOrganizerProfile(ctx, dbConn.DB, organizer.ID, "Abebe Events PLC")
	if err != nil {
		log.Fatal().Err(err).Msg("failed to seed organizer profile")
	}

	attendee, err := ensureUser(ctx, dbConn.DB, hash, "Sara Tesfaye", "attendee@ticketflow.local", domain.RoleAttendee, nil)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to seed attendee")
	}
	_ = attendee
	attendee2, err := ensureUser(ctx, dbConn.DB, hash, "Meron Kassahun", "attendee2@ticketflow.local", domain.RoleAttendee, nil)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to seed second attendee")
	}
	posUser, err := ensureUser(ctx, dbConn.DB, hash, "Bole Ticket Desk", "pos@ticketflow.local", domain.RolePOS, &profileID)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to seed POS account")
	}
	scannerUser, err := ensureUser(ctx, dbConn.DB, hash, "Main Gate Scanner", "scanner@ticketflow.local", domain.RoleScanner, &profileID)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to seed scanner account")
	}

	now := time.Now().UTC()
	dec14 := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	if !dec14.After(now) {
		dec14 = now.AddDate(0, 0, 7)
	}
	featuredEnd := now.Add(7 * 24 * time.Hour)
	musicEventID, err := ensureEvent(ctx, dbConn.DB, profileID, organizer.ID, eventSeed{
		Title:         "Addis Music Festival 2026",
		Slug:          "addis-music-festival-2026",
		Description:   "A full-day celebration of Ethiopian and East African music at Millennium Hall.",
		Category:      domain.CategoryConcert,
		Venue:         "Millennium Hall, Addis Ababa",
		StartAt:       dec14,
		EndAt:         dec14.Add(8 * time.Hour),
		IsFeatured:    true,
		FeaturedUntil: &featuredEnd,
		Status:        domain.EventPublished,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("failed to seed music event")
	}
	dec22 := time.Date(2026, 12, 22, 6, 0, 0, 0, time.UTC)
	if !dec22.After(now) {
		dec22 = now.AddDate(0, 0, 14)
	}
	confEventID, err := ensureEvent(ctx, dbConn.DB, profileID, organizer.ID, eventSeed{
		Title:       "East Africa Tech Conference",
		Slug:        "east-africa-tech-conference-2026",
		Description: "Two days of engineering talks, workshops, and hiring across East Africa.",
		Category:    domain.CategoryConference,
		Venue:       "Skylight Hotel, Addis Ababa",
		StartAt:     dec22,
		EndAt:       dec22.Add(48 * time.Hour),
		Status:      domain.EventPublished,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("failed to seed conference event")
	}
	dec18 := time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)
	if !dec18.After(now) {
		dec18 = now.AddDate(0, 0, 10)
	}
	soldOutEventID, err := ensureEvent(ctx, dbConn.DB, profileID, organizer.ID, eventSeed{
		Title:       "Addis Jazz Rooftop Night",
		Slug:        "addis-jazz-rooftop-night-2026",
		Description: "Intimate rooftop jazz session with limited VIP seating.",
		Category:    domain.CategoryConcert,
		Venue:       "Hyatt Regency Rooftop, Addis Ababa",
		StartAt:     dec18,
		EndAt:       dec18.Add(5 * time.Hour),
		Status:      domain.EventPublished,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("failed to seed sold-out event")
	}
	nov20 := time.Date(2026, 11, 20, 16, 0, 0, 0, time.UTC)
	expiredEventID, err := ensureEvent(ctx, dbConn.DB, profileID, organizer.ID, eventSeed{
		Title:       "Autumn Acoustic Showcase",
		Slug:        "autumn-acoustic-showcase-2026",
		Description: "Past showcase retained in catalog to demonstrate expired event state.",
		Category:    domain.CategoryConcert,
		Venue:       "Fendika Cultural Center, Addis Ababa",
		StartAt:     nov20,
		EndAt:       nov20.Add(4 * time.Hour),
		Status:      domain.EventPublished,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("failed to seed expired event")
	}
	if _, err := ensureEvent(ctx, dbConn.DB, profileID, organizer.ID, eventSeed{
		Title:       "Street Photography Workshop",
		Slug:        "street-photography-workshop-2026",
		Description: "Draft event used to demonstrate the organizer publishing workflow.",
		Category:    domain.CategoryWorkshop,
		Venue:       "Meskel Square, Addis Ababa",
		StartAt:     now.AddDate(0, 1, 15),
		EndAt:       now.AddDate(0, 1, 15).Add(4 * time.Hour),
		Status:      domain.EventDraft,
	}); err != nil {
		log.Fatal().Err(err).Msg("failed to seed draft event")
	}

	ticketTypes := []ticketTypeSeed{
		{EventID: musicEventID, Name: "Regular", PriceMinor: 75000, Quantity: 500, MaxPerOrder: 6, Description: "General admission"},
		{EventID: musicEventID, Name: "VIP", PriceMinor: 200000, Quantity: 100, MaxPerOrder: 4, Description: "Front-stage access and lounge"},
		{EventID: confEventID, Name: "Early Bird", PriceMinor: 120000, Quantity: 150, MaxPerOrder: 5, Description: "Limited early pricing"},
		{EventID: confEventID, Name: "Regular", PriceMinor: 180000, Quantity: 300, MaxPerOrder: 6, Description: "Standard conference pass"},
		{EventID: soldOutEventID, Name: "Rooftop VIP", PriceMinor: 250000, Quantity: 10, MaxPerOrder: 10, Description: "Limited rooftop seating"},
		{EventID: expiredEventID, Name: "General Entry", PriceMinor: 50000, Quantity: 120, MaxPerOrder: 4, Description: "Evening entry"},
	}
	for _, tt := range ticketTypes {
		if err := ensureTicketType(ctx, dbConn.DB, tt, now); err != nil {
			log.Fatal().Err(err).Str("ticket_type", tt.Name).Msg("failed to seed ticket type")
		}
	}

	if err := ensureAssignment(ctx, dbConn.DB, musicEventID, posUser.ID, domain.RolePOS, organizer.ID); err != nil {
		log.Fatal().Err(err).Msg("failed to assign POS to music event")
	}
	if err := ensureAssignment(ctx, dbConn.DB, confEventID, posUser.ID, domain.RolePOS, organizer.ID); err != nil {
		log.Fatal().Err(err).Msg("failed to assign POS to conference")
	}
	if err := ensureAssignment(ctx, dbConn.DB, musicEventID, scannerUser.ID, domain.RoleScanner, organizer.ID); err != nil {
		log.Fatal().Err(err).Msg("failed to assign scanner to music event")
	}
	if err := ensureAssignment(ctx, dbConn.DB, confEventID, scannerUser.ID, domain.RoleScanner, organizer.ID); err != nil {
		log.Fatal().Err(err).Msg("failed to assign scanner to conference")
	}

	if err := ensureAssignment(ctx, dbConn.DB, soldOutEventID, posUser.ID, domain.RolePOS, organizer.ID); err != nil {
		log.Fatal().Err(err).Msg("failed to assign POS to sold-out event")
	}
	if err := ensureAssignment(ctx, dbConn.DB, soldOutEventID, scannerUser.ID, domain.RoleScanner, organizer.ID); err != nil {
		log.Fatal().Err(err).Msg("failed to assign scanner to sold-out event")
	}

	if err := dbConn.DB.Exec(`
		INSERT INTO organizer_balances (organizer_id, currency)
		VALUES (?, ?)
		ON CONFLICT (organizer_id, currency) DO NOTHING
	`, profileID, cfg.Platform.Currency).Error; err != nil {
		log.Fatal().Err(err).Msg("failed to seed organizer balance")
	}

	if err := ensureAssignment(ctx, dbConn.DB, soldOutEventID, posUser.ID, domain.RolePOS, organizer.ID); err != nil {
		log.Fatal().Err(err).Msg("failed to assign POS to sold-out event")
	}
	if err := ensureAssignment(ctx, dbConn.DB, soldOutEventID, scannerUser.ID, domain.RoleScanner, organizer.ID); err != nil {
		log.Fatal().Err(err).Msg("failed to assign scanner to sold-out event")
	}

	if err := dbConn.DB.Exec(`
		UPDATE platform_settings SET default_currency = ?, platform_fee_bps = ? WHERE id = 1
	`, cfg.Platform.Currency, cfg.Platform.FeeBPS).Error; err != nil {
		log.Fatal().Err(err).Msg("failed to update platform settings")
	}

	// Seed default organizer payout account + sample paid online & POS sales (idempotent)
	settingsRepo := postgres.NewPlatformSettingsRepository(dbConn.DB)
	payoutRepo := postgres.NewPayoutRepository(dbConn.DB)
	ledgerRepo := postgres.NewLedgerRepository(dbConn.DB)
	organizerRepo := postgres.NewOrganizerRepository(dbConn.DB)
	userRepo := postgres.NewUserRepository(dbConn.DB)
	eventRepo := postgres.NewEventRepository(dbConn.DB)
	ttRepo := postgres.NewTicketTypeRepository(dbConn.DB)
	assignmentRepo := postgres.NewEventAssignmentRepository(dbConn.DB)
	bookingRepo := postgres.NewBookingRepository(dbConn.DB)
	ticketRepo := postgres.NewTicketRepository(dbConn.DB)

	encSecret := cfg.Security.EncryptionKey
	if encSecret == "" {
		encSecret = cfg.JWT.Secret
	}
	financeUC := application.NewFinanceUseCase(
		settingsRepo, payoutRepo, ledgerRepo, organizerRepo, userRepo, eventRepo, assignmentRepo,
		bookingRepo, ticketRepo, postgres.NewRefundRequestRepository(dbConn.DB),
		worker.NewSmtpDispatcher(worker.SMTPConfig{
			Host:      cfg.SMTP.Host,
			Port:      cfg.SMTP.Port,
			User:      cfg.SMTP.User,
			Password:  cfg.SMTP.Password,
			FromEmail: cfg.SMTP.FromEmail,
			FromName:  cfg.SMTP.FromName,
		}),
		postgres.NewFinanceTxRepository(dbConn.DB, bookingRepo, eventRepo, settingsRepo), encSecret,
	)
	bookingUC := application.NewBookingUseCase(
		bookingRepo, ticketRepo, eventRepo, ttRepo, assignmentRepo,
		postgres.NewRefundRequestRepository(dbConn.DB),
		worker.NewSmtpDispatcher(worker.SMTPConfig{
			Host:      cfg.SMTP.Host,
			Port:      cfg.SMTP.Port,
			User:      cfg.SMTP.User,
			Password:  cfg.SMTP.Password,
			FromEmail: cfg.SMTP.FromEmail,
			FromName:  cfg.SMTP.FromName,
		}),
		postgres.NewBookingTxRepository(dbConn.DB),
		application.WithPaymentGateway(payment.NewSimulatedGateway(0)),
		application.WithPlatformSettingsRepo(settingsRepo),
	)

	existingAccs, _ := financeUC.ListPayoutAccounts(ctx, organizer.ID)
	if len(existingAccs) == 0 {
		if _, err := financeUC.CreatePayoutAccount(ctx, organizer.ID, application.CreatePayoutAccountInput{
			AccountType:   domain.PayoutAccountTypeBank,
			Label:         "Abebe Events CBE",
			AccountName:   "Abebe Events PLC",
			AccountNumber: "1000456789012",
			Institution:   "cbe",
			IsDefault:     true,
		}); err != nil {
			log.Warn().Err(err).Msg("failed to seed default organizer payout account")
		}
		if _, err := financeUC.CreatePayoutAccount(ctx, organizer.ID, application.CreatePayoutAccountInput{
			AccountType:   domain.PayoutAccountTypeWallet,
			Label:         "Abebe Telebirr Merchant",
			AccountName:   "Abebe Events PLC",
			AccountNumber: "+251911223344",
			Institution:   "telebirr",
			IsDefault:     false,
		}); err != nil {
			log.Warn().Err(err).Msg("failed to seed wallet organizer payout account")
		}
		existingAccs, _ = financeUC.ListPayoutAccounts(ctx, organizer.ID)
	}

	musicRegularID, foundRegular, _ := lookupUUID(ctx, dbConn.DB, `SELECT id::text FROM ticket_types WHERE event_id = ? AND name = 'Regular'`, musicEventID)
	if foundRegular {
		// 1. Online paid booking (valid tickets)
		onlineKey := "seed-online-booking-1"
		b, err := bookingUC.CreateBooking(ctx, &attendee.ID, application.CreateBookingInput{
			EventID:        musicEventID,
			TicketTypeID:   musicRegularID,
			Quantity:       2,
			IdempotencyKey: &onlineKey,
			CustomerName:   &attendee.Name,
		})
		if err == nil && b.Status == domain.BookingPending {
			payKey := "seed-online-pay-1"
			_, _ = bookingUC.PayBooking(ctx, b.ID, attendee.ID, domain.RoleAttendee, application.PayBookingInput{
				Method:         domain.PaymentOnline,
				Provider:       "telebirr",
				IdempotencyKey: &payKey,
			})
		}

		// 2. Online paid booking with checked-in (used) ticket + check_ins row
		checkedKey := "seed-online-booking-used"
		bUsed, err := bookingUC.CreateBooking(ctx, &attendee.ID, application.CreateBookingInput{
			EventID:        musicEventID,
			TicketTypeID:   musicRegularID,
			Quantity:       2,
			IdempotencyKey: &checkedKey,
			CustomerName:   &attendee.Name,
		})
		if err == nil && bUsed.Status == domain.BookingPending {
			payUsedKey := "seed-online-pay-used"
			paid, payErr := bookingUC.PayBooking(ctx, bUsed.ID, attendee.ID, domain.RoleAttendee, application.PayBookingInput{
				Method:         domain.PaymentOnline,
				Provider:       "cbebirr",
				IdempotencyKey: &payUsedKey,
			})
			if payErr == nil {
				var qrTok string
				if err := dbConn.DB.Raw(`SELECT qr_token FROM tickets WHERE booking_id = ? LIMIT 1`, paid.ID).Scan(&qrTok).Error; err == nil && qrTok != "" {
					_, _ = bookingUC.CheckInTicketWithRole(ctx, qrTok, scannerUser.ID, domain.RoleScanner)
				}
			}
		}

		// 3. POS cash sale (valid ticket)
		posKey := "seed-pos-sale-1"
		walkIn := "Dawit Walk-in"
		_, _ = bookingUC.CreatePOSSale(ctx, posUser.ID, domain.RolePOS, application.CreatePOSSaleInput{
			EventID:        musicEventID,
			TicketTypeID:   musicRegularID,
			Quantity:       2,
			IdempotencyKey: &posKey,
			CustomerName:   &walkIn,
		})
	}

	confEarlyID, foundConfEarly, _ := lookupUUID(ctx, dbConn.DB, `SELECT id::text FROM ticket_types WHERE event_id = ? AND name = 'Early Bird'`, confEventID)
	if foundConfEarly {
		// 4. Online paid + refunded booking (with approved refund request + reversal ledger)
		refundKey := "seed-online-booking-refunded"
		bRef, err := bookingUC.CreateBooking(ctx, &attendee.ID, application.CreateBookingInput{
			EventID:        confEventID,
			TicketTypeID:   confEarlyID,
			Quantity:       1,
			IdempotencyKey: &refundKey,
			CustomerName:   &attendee.Name,
		})
		if err == nil && bRef.Status == domain.BookingPending {
			payRefKey := "seed-online-pay-refunded"
			if _, payErr := bookingUC.PayBooking(ctx, bRef.ID, attendee.ID, domain.RoleAttendee, application.PayBookingInput{
				Method:         domain.PaymentOnline,
				Provider:       "chapa",
				IdempotencyKey: &payRefKey,
			}); payErr == nil {
				if rr, rrErr := bookingUC.RequestRefund(ctx, attendee.ID, bRef.ID); rrErr == nil {
					note := "Schedule conflict refund approved"
					_, _ = financeUC.ApproveRefundRequest(ctx, organizer.ID, rr.ID, &note)
				}
			}
		}

		// 5. Pending online booking (ready for checkout retry)
		pendingKey := "seed-online-booking-pending"
		_, _ = bookingUC.CreateBooking(ctx, &attendee.ID, application.CreateBookingInput{
			EventID:        confEventID,
			TicketTypeID:   confEarlyID,
			Quantity:       1,
			IdempotencyKey: &pendingKey,
			CustomerName:   &attendee.Name,
		})

		// 6. Expired online booking
		expKey := "seed-online-booking-expired"
		if bExp, err := bookingUC.CreateBooking(ctx, &attendee.ID, application.CreateBookingInput{
			EventID:        confEventID,
			TicketTypeID:   confEarlyID,
			Quantity:       1,
			IdempotencyKey: &expKey,
			CustomerName:   &attendee.Name,
		}); err == nil && bExp.Status == domain.BookingPending {
			_ = dbConn.DB.Exec(`UPDATE bookings SET status = 'expired', expires_at = NOW() - INTERVAL '2 hours' WHERE id = ?`, bExp.ID).Error
		}

		// 7. POS cash sale on conference + checked in
		posConfKey := "seed-pos-sale-conf-used"
		if bPOS2, err := bookingUC.CreatePOSSale(ctx, posUser.ID, domain.RolePOS, application.CreatePOSSaleInput{
			EventID:        confEventID,
			TicketTypeID:   confEarlyID,
			Quantity:       1,
			IdempotencyKey: &posConfKey,
			CustomerName:   &attendee2.Name,
		}); err == nil {
			var qrTok string
			if err := dbConn.DB.Raw(`SELECT qr_token FROM tickets WHERE booking_id = ? LIMIT 1`, bPOS2.ID).Scan(&qrTok).Error; err == nil && qrTok != "" {
				_, _ = bookingUC.CheckInTicketWithRole(ctx, qrTok, scannerUser.ID, domain.RoleScanner)
			}
		}
	}

	// 8. Sold-out event: attendee2 purchases all 10 VIP seats
	rooftopVIPID, foundRooftop, _ := lookupUUID(ctx, dbConn.DB, `SELECT id::text FROM ticket_types WHERE event_id = ? AND name = 'Rooftop VIP'`, soldOutEventID)
	if foundRooftop {
		soldOutKey := "seed-sold-out-rooftop"
		if bSO, err := bookingUC.CreateBooking(ctx, &attendee2.ID, application.CreateBookingInput{
			EventID:        soldOutEventID,
			TicketTypeID:   rooftopVIPID,
			Quantity:       10,
			IdempotencyKey: &soldOutKey,
			CustomerName:   &attendee2.Name,
		}); err == nil && bSO.Status == domain.BookingPending {
			paySOKey := "seed-sold-out-rooftop-pay"
			_, _ = bookingUC.PayBooking(ctx, bSO.ID, attendee2.ID, domain.RoleAttendee, application.PayBookingInput{
				Method:         domain.PaymentOnline,
				Provider:       "telebirr",
				IdempotencyKey: &paySOKey,
			})
		}
	}

	// 9. Organizer payout history (1 approved, 1 pending, 1 rejected)
	var payoutCount int64
	_ = dbConn.DB.Raw(`SELECT COUNT(*) FROM payout_requests WHERE organizer_id = ?`, profileID).Scan(&payoutCount).Error
	if payoutCount == 0 && len(existingAccs) > 0 {
		adminActorID := organizer.ID
		if lookedUpAdmin, foundAdmin, _ := lookupUUID(ctx, dbConn.DB, `SELECT id::text FROM users WHERE role = 'admin' LIMIT 1`); foundAdmin {
			adminActorID = lookedUpAdmin
		}
		accID := existingAccs[0].ID
		pKey1 := "seed-payout-approved-1"
		if p1, err := financeUC.CreatePayoutRequest(ctx, organizer.ID, application.CreatePayoutRequestInput{
			PayoutAccountID: accID,
			AmountMinor:     50000,
			IdempotencyKey:  &pKey1,
		}); err == nil {
			note1 := "Settled via CBE transfer"
			_, _ = financeUC.ApprovePayoutRequest(ctx, adminActorID, p1.ID, &note1)
		}
		pKey2 := "seed-payout-rejected-1"
		if p2, err := financeUC.CreatePayoutRequest(ctx, organizer.ID, application.CreatePayoutRequestInput{
			PayoutAccountID: accID,
			AmountMinor:     25000,
			IdempotencyKey:  &pKey2,
		}); err == nil {
			note2 := "Duplicate monthly settlement request"
			_, _ = financeUC.RejectPayoutRequest(ctx, adminActorID, p2.ID, &note2)
		}
		pKey3 := "seed-payout-pending-1"
		_, _ = financeUC.CreatePayoutRequest(ctx, organizer.ID, application.CreatePayoutRequestInput{
			PayoutAccountID: accID,
			AmountMinor:     30000,
			IdempotencyKey:  &pKey3,
		})
	}

	seededOrgs, seededEvents, uploadedImgs, err := seedCatalogDataset(ctx, dbConn.DB, cfg, hash, *imagesDir, now)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to seed catalog dataset")
	}
	log.Info().Int("organizers", seededOrgs).Int("events", seededEvents).Int("images_uploaded", uploadedImgs).Msg("catalog dataset seeded")

	seedRichSalesAndPayouts(ctx, dbConn.DB, bookingUC, financeUC, organizer.ID, attendee.ID, attendee2.ID, attendee.Name, attendee2.Name, posUser.ID, scannerUser.ID)
	seedMultiCurrencyAndConflicts(ctx, dbConn.DB, bookingUC, financeUC, organizer.ID, profileID, musicEventID, attendee.ID, attendee.Name, posUser.ID, scannerUser.ID, existingAccs, now)
	if err := application.NewTrendingWorker(eventRepo, 0).RunOnce(ctx); err != nil {
		log.Warn().Err(err).Msg("failed to compute initial trending scores")
	}

	fmt.Println()
	fmt.Println("============================================================")
	fmt.Println(" DEMO DATA SEEDED")
	fmt.Println("============================================================")
	fmt.Printf(" Demo password for every demo account: %s\n\n", demoPassword)
	fmt.Println(" organizer@ticketflow.local  (organizer, approved)")
	fmt.Println(" attendee@ticketflow.local   (attendee)")
	fmt.Println(" attendee2@ticketflow.local  (attendee)")
	fmt.Println(" pos@ticketflow.local        (point of sale)")
	fmt.Println(" scanner@ticketflow.local    (scanner)")
	fmt.Println("------------------------------------------------------------")
	fmt.Println(" Create an administrator with:")
	fmt.Println("   go run ./cmd/admin -email admin@ticketflow.local -password 'Admin123!ChangeMe' -name 'Platform Admin'")
	fmt.Println("============================================================")
}

type eventSeed struct {
	Title         string
	Slug          string
	Description   string
	Category      domain.EventCategory
	Venue         string
	City          string
	Country       string
	LocationURL   *string
	StartAt       time.Time
	EndAt         time.Time
	Timezone      string
	Currency      string
	CoverImageURL *string
	IsFeatured    bool
	FeaturedUntil *time.Time
	IsTrending    bool
	MinAge        int
	Tags          []string
	ShortCode     *string
	Status        domain.EventStatus
}

type ticketTypeSeed struct {
	EventID     uuid.UUID
	Name        string
	Description string
	PriceMinor  int64
	Currency    string
	Quantity    int
	MaxPerOrder int
}

func ensureUser(ctx context.Context, db *gorm.DB, passwordHash, name, email string, role domain.Role, organizerID *uuid.UUID) (*domain.User, error) {
	repo := postgres.NewUserRepository(db)
	email = strings.ToLower(strings.TrimSpace(email))
	existing, err := repo.FindByEmail(ctx, email)
	if err == nil && existing != nil {
		return existing, nil
	}

	user := &domain.User{
		ID:           uuid.New(),
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
		Status:       domain.UserStatusActive,
		OrganizerID:  organizerID,
	}
	if err := repo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// lookupUUID runs a single-column UUID query and parses the result manually.
// Scanning directly into uuid.UUID fails with pgx because the driver returns a
// string, so we cast to text and parse it ourselves.
func lookupUUID(ctx context.Context, db *gorm.DB, query string, args ...any) (uuid.UUID, bool, error) {
	var raw string
	err := db.WithContext(ctx).Raw(query, args...).Scan(&raw).Error
	if err != nil {
		return uuid.Nil, false, err
	}
	if strings.TrimSpace(raw) == "" {
		return uuid.Nil, false, nil
	}
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("parse uuid %q: %w", raw, err)
	}
	return parsed, true, nil
}

func ensureOrganizerProfile(ctx context.Context, db *gorm.DB, userID uuid.UUID, businessName string) (uuid.UUID, error) {
	id, found, err := lookupUUID(ctx, db, `SELECT id::text FROM organizer_profiles WHERE user_id = ?`, userID)
	if err != nil {
		return uuid.Nil, err
	}
	if found {
		return id, nil
	}

	id = uuid.New()
	err = db.WithContext(ctx).Exec(`
		INSERT INTO organizer_profiles (id, user_id, business_name, approval_status, approved_at)
		VALUES (?, ?, ?, 'approved', NOW())
		ON CONFLICT (user_id) DO NOTHING
	`, id, userID, businessName).Error
	if err != nil {
		return uuid.Nil, err
	}
	id, found, err = lookupUUID(ctx, db, `SELECT id::text FROM organizer_profiles WHERE user_id = ?`, userID)
	if err != nil {
		return uuid.Nil, err
	}
	if !found {
		return uuid.Nil, fmt.Errorf("organizer profile for user %s not found after insert", userID)
	}
	return id, nil
}

func ensureEvent(ctx context.Context, db *gorm.DB, organizerID, createdBy uuid.UUID, seed eventSeed) (uuid.UUID, error) {
	id, found, err := lookupUUID(ctx, db, `SELECT id::text FROM events WHERE slug = ?`, seed.Slug)
	if err != nil {
		return uuid.Nil, err
	}
	if found {
		return id, nil
	}

	city := seed.City
	if city == "" {
		city = "Addis Ababa"
	}
	country := seed.Country
	if country == "" {
		country = "Ethiopia"
	}
	tz := seed.Timezone
	if tz == "" {
		tz = "Africa/Addis_Ababa"
	}
	currency := seed.Currency
	if currency == "" {
		currency = "ETB"
	}
	tagsJSON, _ := json.Marshal(seed.Tags)
	if len(seed.Tags) == 0 {
		tagsJSON = []byte("[]")
	}

	id = uuid.New()
	var rawID string
	var publishedAt any
	if seed.Status == domain.EventPublished {
		publishedAt = time.Now().UTC()
	}
	err = db.WithContext(ctx).Exec(`
		INSERT INTO events (
			id, organizer_id, title, slug, description, category, venue,
			city, country, location_url, start_at, end_at, timezone, currency,
			cover_image_url, is_featured, featured_until, is_trending, min_age, tags, short_code,
			status, published_at, created_by
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?, ?, ?, ?)
		ON CONFLICT (slug) DO NOTHING
	`, id, organizerID, seed.Title, seed.Slug, seed.Description, string(seed.Category), seed.Venue,
		city, country, seed.LocationURL, seed.StartAt, seed.EndAt, tz, currency,
		seed.CoverImageURL, seed.IsFeatured, seed.FeaturedUntil, seed.IsTrending, seed.MinAge, string(tagsJSON), seed.ShortCode,
		string(seed.Status), publishedAt, createdBy).Error
	if err != nil {
		return uuid.Nil, err
	}
	if err := db.WithContext(ctx).Raw(`SELECT id::text FROM events WHERE slug = ?`, seed.Slug).Scan(&rawID).Error; err != nil {
		return uuid.Nil, err
	}
	if rawID == "" {
		return uuid.Nil, fmt.Errorf("event %q not found after insert", seed.Slug)
	}
	id, err = uuid.Parse(rawID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("parse event id %q: %w", rawID, err)
	}
	return id, nil
}

func ensureTicketType(ctx context.Context, db *gorm.DB, seed ticketTypeSeed, now time.Time) error {
	_, found, err := lookupUUID(ctx, db, `
		SELECT id::text FROM ticket_types WHERE event_id = ? AND name = ?
	`, seed.EventID, seed.Name)
	if err != nil {
		return err
	}
	if found {
		return nil
	}

	currency := seed.Currency
	if currency == "" {
		currency = "ETB"
	}
	return db.WithContext(ctx).Exec(`
		INSERT INTO ticket_types (id, event_id, name, description, price_minor, currency, quantity_total, sale_start, sale_end, max_per_order)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (event_id, name) DO NOTHING
	`, uuid.New(), seed.EventID, seed.Name, seed.Description, seed.PriceMinor, currency, seed.Quantity, now.Add(-30*24*time.Hour), now.AddDate(0, 6, 0), seed.MaxPerOrder).Error
}

func ensureAssignment(ctx context.Context, db *gorm.DB, eventID, userID uuid.UUID, role domain.Role, assignedBy uuid.UUID) error {
	return db.WithContext(ctx).Exec(`
		INSERT INTO event_assignments (id, event_id, user_id, assignment_role, assigned_by)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (event_id, user_id, assignment_role) DO NOTHING
	`, uuid.New(), eventID, userID, string(role), assignedBy).Error
}

func cleanTables(db *gorm.DB) error {
	tables := []string{
		"check_ins", "ledger_entries", "ledger_transactions", "organizer_balances",
		"payout_requests", "payout_accounts", "tickets", "payments", "booking_items",
		"bookings", "event_assignments", "ticket_types", "events",
		"organizer_profiles", "password_reset_tokens", "sessions", "users",
		"platform_settings",
	}
	for _, table := range tables {
		if err := db.Exec("TRUNCATE TABLE " + table + " RESTART IDENTITY CASCADE").Error; err != nil {
			return fmt.Errorf("truncate %s: %w", table, err)
		}
	}
	defaultSchema := model.JSONMap(domain.DefaultPayoutAccountSchema())
	if err := db.Exec(`
		INSERT INTO platform_settings (id, payout_account_schema)
		VALUES (1, ?::jsonb)
		ON CONFLICT (id) DO UPDATE SET payout_account_schema = EXCLUDED.payout_account_schema
	`, defaultSchema).Error; err != nil {
		return err
	}
	return nil
}

func resolveImagesDir(flagDir string) string {
	if strings.TrimSpace(flagDir) != "" {
		if info, err := os.Stat(flagDir); err == nil && info.IsDir() {
			return flagDir
		}
		return ""
	}
	for _, candidate := range []string{
		".agents/scratch/seed_images",
		"../../.agents/scratch/seed_images",
	} {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return ""
}

func initMinIOClient(ctx context.Context, cfg *config.Config) *minio.Client {
	if cfg.Storage.Endpoint == "" {
		return nil
	}
	client, err := minio.New(cfg.Storage.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.Storage.AccessKey, cfg.Storage.SecretKey, ""),
		Secure: cfg.Storage.UseSSL,
	})
	if err != nil {
		return nil
	}
	exists, err := client.BucketExists(ctx, cfg.Storage.Bucket)
	if err != nil {
		return nil
	}
	if !exists {
		if err := client.MakeBucket(ctx, cfg.Storage.Bucket, minio.MakeBucketOptions{}); err != nil {
			return nil
		}
	}
	policy := fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::%s/*"]}]}`, cfg.Storage.Bucket)
	_ = client.SetBucketPolicy(ctx, cfg.Storage.Bucket, policy)
	return client
}

func uploadSeedImage(ctx context.Context, client *minio.Client, cfg *config.Config, dir, filename string) (string, error) {
	if client == nil || dir == "" || filename == "" {
		return "", nil
	}
	fullPath := filepath.Join(dir, filename)
	if _, err := os.Stat(fullPath); err != nil {
		return "", nil
	}
	objectKey := "events/" + filename
	contentType := mime.TypeByExtension(filepath.Ext(filename))
	if contentType == "" {
		contentType = "image/jpeg"
	}
	if _, err := client.FPutObject(ctx, cfg.Storage.Bucket, objectKey, fullPath, minio.PutObjectOptions{ContentType: contentType}); err != nil {
		return "", err
	}
	base := strings.TrimRight(cfg.Storage.PublicURL, "/")
	if base == "" {
		scheme := "http"
		if cfg.Storage.UseSSL {
			scheme = "https"
		}
		base = fmt.Sprintf("%s://%s", scheme, cfg.Storage.Endpoint)
	}
	return fmt.Sprintf("%s/%s/%s", base, cfg.Storage.Bucket, objectKey), nil
}

func seedCatalogDataset(ctx context.Context, db *gorm.DB, cfg *config.Config, passwordHash, imagesFlag string, now time.Time) (int, int, int, error) {
	var payload catalogSeedPayload
	if err := json.Unmarshal(catalogDataJSON, &payload); err != nil {
		return 0, 0, 0, fmt.Errorf("parse embedded catalog_data.json: %w", err)
	}

	type orgRef struct {
		userID    uuid.UUID
		profileID uuid.UUID
	}
	orgsByKey := make(map[string]orgRef, len(payload.Organizers))
	for _, o := range payload.Organizers {
		u, err := ensureUser(ctx, db, passwordHash, o.Name, o.Email, domain.RoleOrganizer, nil)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("seed organizer %s: %w", o.Email, err)
		}
		pID, err := ensureOrganizerProfile(ctx, db, u.ID, o.BusinessName)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("seed organizer profile %s: %w", o.BusinessName, err)
		}
		if o.Description != "" {
			_ = db.WithContext(ctx).Exec(`UPDATE organizer_profiles SET description = COALESCE(NULLIF(description, ''), ?) WHERE id = ?`, o.Description, pID).Error
		}
		if o.ApprovalStatus == "pending" || o.ApprovalStatus == "rejected" {
			var rejReason any
			if strings.TrimSpace(o.RejectionReason) != "" {
				rejReason = o.RejectionReason
			}
			_ = db.WithContext(ctx).Exec(`UPDATE organizer_profiles SET approval_status = ?, rejection_reason = ?, approved_at = NULL WHERE id = ?`, o.ApprovalStatus, rejReason, pID).Error
		}
		orgsByKey[o.Key] = orgRef{userID: u.ID, profileID: pID}
	}

	resolvedDir := resolveImagesDir(imagesFlag)
	var minioClient *minio.Client
	if resolvedDir != "" {
		minioClient = initMinIOClient(ctx, cfg)
	}

	uploaded := 0
	for _, ev := range payload.Events {
		ref, ok := orgsByKey[ev.OrganizerKey]
		if !ok {
			continue
		}
		startAt, err := time.Parse(time.RFC3339, ev.StartAt)
		if err != nil {
			startAt = now.AddDate(0, 0, 14)
		}
		endAt, err := time.Parse(time.RFC3339, ev.EndAt)
		if err != nil || !endAt.After(startAt) {
			endAt = startAt.Add(4 * time.Hour)
		}

		var coverURL *string
		if minioClient != nil && ev.CoverFilename != "" {
			if url, upErr := uploadSeedImage(ctx, minioClient, cfg, resolvedDir, ev.CoverFilename); upErr == nil && url != "" {
				coverURL = &url
				uploaded++
			}
		}

		var locURL *string
		if strings.TrimSpace(ev.LocationURL) != "" {
			u := strings.TrimSpace(ev.LocationURL)
			locURL = &u
		}
		var shortCode *string
		if strings.TrimSpace(ev.ShortCode) != "" {
			sc := strings.TrimSpace(ev.ShortCode)
			shortCode = &sc
		}

		eventID, err := ensureEvent(ctx, db, ref.profileID, ref.userID, eventSeed{
			Title:         ev.Title,
			Slug:          ev.Slug,
			Description:   ev.Description,
			Category:      domain.EventCategory(ev.Category),
			Venue:         ev.Venue,
			City:          ev.City,
			Country:       ev.Country,
			LocationURL:   locURL,
			StartAt:       startAt,
			EndAt:         endAt,
			Timezone:      ev.Timezone,
			Currency:      ev.Currency,
			CoverImageURL: coverURL,
			IsFeatured:    ev.IsFeatured,
			IsTrending:    ev.IsTrending,
			MinAge:        ev.MinAge,
			Tags:          ev.Tags,
			ShortCode:     shortCode,
			Status:        domain.EventStatus(ev.Status),
		})
		if err != nil {
			return 0, 0, 0, fmt.Errorf("seed event %s: %w", ev.Slug, err)
		}
		if coverURL != nil {
			_ = db.WithContext(ctx).Exec(`UPDATE events SET cover_image_url = ? WHERE id = ? AND (cover_image_url IS NULL OR cover_image_url = '')`, *coverURL, eventID).Error
		}
		for _, tt := range ev.TicketTypes {
			if err := ensureTicketType(ctx, db, ticketTypeSeed{
				EventID:     eventID,
				Name:        tt.Name,
				Description: tt.Description,
				PriceMinor:  tt.PriceMinor,
				Quantity:    tt.QuantityTotal,
				MaxPerOrder: 6,
			}, now); err != nil {
				return 0, 0, 0, fmt.Errorf("seed ticket type %s/%s: %w", ev.Slug, tt.Name, err)
			}
		}
	}

	return len(payload.Organizers), len(payload.Events), uploaded, nil
}

func seedRichSalesAndPayouts(
	ctx context.Context,
	db *gorm.DB,
	bookingUC application.BookingUseCase,
	financeUC application.FinanceUseCase,
	defaultOrgUserID, attendee1ID, attendee2ID uuid.UUID,
	attendee1Name, attendee2Name string,
	posUserID, scannerUserID uuid.UUID,
) {
	type sellableRow struct {
		EventID         string `gorm:"column:event_id"`
		TicketTypeID    string `gorm:"column:ticket_type_id"`
		OrganizerUserID string `gorm:"column:organizer_user_id"`
		BusinessName    string `gorm:"column:business_name"`
	}
	var rows []sellableRow
	if err := db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (e.id)
			e.id::text AS event_id,
			tt.id::text AS ticket_type_id,
			op.user_id::text AS organizer_user_id,
			op.business_name AS business_name
		FROM events e
		JOIN ticket_types tt ON tt.event_id = e.id
		JOIN organizer_profiles op ON op.id = e.organizer_id
		WHERE e.status = 'published'
		  AND e.end_at > NOW()
		  AND tt.price_minor > 0
		  AND (tt.quantity_total - tt.quantity_sold) >= 5
		ORDER BY e.id, tt.price_minor ASC
		LIMIT 24
	`).Scan(&rows).Error; err != nil || len(rows) == 0 {
		return
	}

	providers := []string{"telebirr", "cbebirr", "chapa", "amole", "mpesa", "card"}
	orgUsers := make(map[string]string)

	for i, row := range rows {
		evID, err1 := uuid.Parse(row.EventID)
		ttID, err2 := uuid.Parse(row.TicketTypeID)
		orgUID, err3 := uuid.Parse(row.OrganizerUserID)
		if err1 != nil || err2 != nil || err3 != nil {
			continue
		}
		orgUsers[row.OrganizerUserID] = row.BusinessName

		buyerID := attendee1ID
		buyerName := attendee1Name
		if i%2 == 1 {
			buyerID = attendee2ID
			buyerName = attendee2Name
		}

		// Online paid booking
		bKey := fmt.Sprintf("seed-rich-online-%d", i+1)
		qty := 1 + (i % 3)
		if b, err := bookingUC.CreateBooking(ctx, &buyerID, application.CreateBookingInput{
			EventID:        evID,
			TicketTypeID:   ttID,
			Quantity:       qty,
			IdempotencyKey: &bKey,
			CustomerName:   &buyerName,
		}); err == nil && b.Status == domain.BookingPending {
			pKey := fmt.Sprintf("seed-rich-pay-%d", i+1)
			if paid, payErr := bookingUC.PayBooking(ctx, b.ID, buyerID, domain.RoleAttendee, application.PayBookingInput{
				Method:         domain.PaymentOnline,
				Provider:       providers[i%len(providers)],
				IdempotencyKey: &pKey,
			}); payErr == nil && i%4 == 0 {
				var qrTok string
				if err := db.Raw(`SELECT qr_token FROM tickets WHERE booking_id = ? LIMIT 1`, paid.ID).Scan(&qrTok).Error; err == nil && qrTok != "" {
					// Organizer or assigned scanner can check in
					actor := orgUID
					actorRole := domain.RoleOrganizer
					if orgUID == defaultOrgUserID {
						actor = scannerUserID
						actorRole = domain.RoleScanner
					}
					_, _ = bookingUC.CheckInTicketWithRole(ctx, qrTok, actor, actorRole)
				}
			}
		}

		// POS cash sale on every 3rd event (organizer-owned POS sale)
		if i%3 == 0 {
			posKey := fmt.Sprintf("seed-rich-pos-%d", i+1)
			walkIn := fmt.Sprintf("Walk-in Guest %d", i+1)
			actor := orgUID
			actorRole := domain.RoleOrganizer
			if orgUID == defaultOrgUserID {
				actor = posUserID
				actorRole = domain.RolePOS
			}
			_, _ = bookingUC.CreatePOSSale(ctx, actor, actorRole, application.CreatePOSSaleInput{
				EventID:        evID,
				TicketTypeID:   ttID,
				Quantity:       1,
				IdempotencyKey: &posKey,
				CustomerName:   &walkIn,
			})
		}
	}

	// Seed 10+ payout requests across active organizers
	adminActorID := defaultOrgUserID
	if lookedUpAdmin, foundAdmin, _ := lookupUUID(ctx, db, `SELECT id::text FROM users WHERE role = 'admin' LIMIT 1`); foundAdmin {
		adminActorID = lookedUpAdmin
	}

	idx := 0
	for orgUIDStr, bizName := range orgUsers {
		if idx >= 8 {
			break
		}
		orgUID, err := uuid.Parse(orgUIDStr)
		if err != nil {
			continue
		}
		idx++

		accs, _ := financeUC.ListPayoutAccounts(ctx, orgUID)
		if len(accs) == 0 {
			acc, err := financeUC.CreatePayoutAccount(ctx, orgUID, application.CreatePayoutAccountInput{
				AccountType:   domain.PayoutAccountTypeBank,
				Label:         bizName + " CBE",
				AccountName:   bizName,
				AccountNumber: fmt.Sprintf("10009900%04d", idx),
				Institution:   "cbe",
				IsDefault:     true,
			})
			if err != nil {
				continue
			}
			accs = []*domain.PayoutAccount{acc}
		}
		accID := accs[0].ID

		pKey := fmt.Sprintf("seed-rich-payout-%d", idx)
		pr, err := financeUC.CreatePayoutRequest(ctx, orgUID, application.CreatePayoutRequestInput{
			PayoutAccountID: accID,
			AmountMinor:     15000,
			IdempotencyKey:  &pKey,
		})
		if err != nil {
			continue
		}
		switch idx % 3 {
		case 0:
			note := "Approved batch settlement"
			_, _ = financeUC.ApprovePayoutRequest(ctx, adminActorID, pr.ID, &note)
		case 1:
			// Leave pending
		case 2:
			note := "Bank verification pending document"
			_, _ = financeUC.RejectPayoutRequest(ctx, adminActorID, pr.ID, &note)
		}
	}
}

func seedMultiCurrencyAndConflicts(
	ctx context.Context,
	db *gorm.DB,
	bookingUC application.BookingUseCase,
	financeUC application.FinanceUseCase,
	organizerUserID, profileID, musicEventID, attendeeID uuid.UUID,
	attendeeName string,
	posUserID, scannerUserID uuid.UUID,
	existingAccs []*domain.PayoutAccount,
	now time.Time,
) {
	usdStart := now.AddDate(0, 0, 21)
	usdEventID, err := ensureEvent(ctx, db, profileID, organizerUserID, eventSeed{
		Title:       "Addis Global FinTech & Diaspora Summit",
		Slug:        "addis-global-fintech-summit-usd-2026",
		Description: "International FinTech & diaspora investment forum priced in USD.",
		Category:    domain.CategoryConference,
		Venue:       "African Union Hall, Addis Ababa",
		StartAt:     usdStart,
		EndAt:       usdStart.Add(8 * time.Hour),
		Currency:    "USD",
		Status:      domain.EventPublished,
	})
	if err != nil {
		return
	}

	_ = ensureTicketType(ctx, db, ticketTypeSeed{
		EventID:     usdEventID,
		Name:        "International Delegate Pass",
		Description: "Full conference access in USD",
		PriceMinor:  12000,
		Currency:    "USD",
		Quantity:    150,
		MaxPerOrder: 5,
	}, now)
	_ = ensureTicketType(ctx, db, ticketTypeSeed{
		EventID:     usdEventID,
		Name:        "VIP Executive Pass",
		Description: "Executive lounge + speaker dinner in USD",
		PriceMinor:  25000,
		Currency:    "USD",
		Quantity:    40,
		MaxPerOrder: 4,
	}, now)
	_ = ensureAssignment(ctx, db, usdEventID, posUserID, domain.RolePOS, organizerUserID)
	_ = ensureAssignment(ctx, db, usdEventID, scannerUserID, domain.RoleScanner, organizerUserID)

	delegateTTID, foundDelegate, _ := lookupUUID(ctx, db, `SELECT id::text FROM ticket_types WHERE event_id = ? AND name = 'International Delegate Pass'`, usdEventID)
	if foundDelegate {
		bkKey := "seed-usd-online-1"
		if bk, err := bookingUC.CreateBooking(ctx, &attendeeID, application.CreateBookingInput{
			EventID:        usdEventID,
			TicketTypeID:   delegateTTID,
			Quantity:       2,
			IdempotencyKey: &bkKey,
			CustomerName:   &attendeeName,
		}); err == nil && bk.Status == domain.BookingPending {
			payKey := "seed-usd-online-pay-1"
			_, _ = bookingUC.PayBooking(ctx, bk.ID, attendeeID, domain.RoleAttendee, application.PayBookingInput{
				Method:         domain.PaymentOnline,
				Provider:       "card",
				IdempotencyKey: &payKey,
			})
		}
	}

	vipTTID, foundVIP, _ := lookupUUID(ctx, db, `SELECT id::text FROM ticket_types WHERE event_id = ? AND name = 'VIP Executive Pass'`, usdEventID)
	if foundVIP {
		posKey := "seed-usd-pos-1"
		walkIn := "International Walk-In"
		_, _ = bookingUC.CreatePOSSale(ctx, posUserID, domain.RolePOS, application.CreatePOSSaleInput{
			EventID:        usdEventID,
			TicketTypeID:   vipTTID,
			Quantity:       1,
			IdempotencyKey: &posKey,
			CustomerName:   &walkIn,
		})
	}

	if len(existingAccs) > 0 {
		usd := "USD"
		usdPayoutKey := "seed-usd-payout-pending-1"
		_, _ = financeUC.CreatePayoutRequest(ctx, organizerUserID, application.CreatePayoutRequestInput{
			PayoutAccountID: existingAccs[0].ID,
			AmountMinor:     10000,
			Currency:        &usd,
			IdempotencyKey:  &usdPayoutKey,
		})
	}

	// Simulate duplicate/offline check-in conflicts on Addis Music Festival 2026 for visualization
	var conflictCount int64
	_ = db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM check_in_conflicts WHERE event_id = ?`, musicEventID).Scan(&conflictCount).Error
	if conflictCount == 0 {
		type usedTicketRow struct {
			ID     uuid.UUID
			UsedAt *time.Time
			UsedBy *uuid.UUID
		}
		var used []usedTicketRow
		_ = db.WithContext(ctx).Raw(`
			SELECT id, used_at, used_by
			FROM tickets
			WHERE event_id = ? AND status = 'used'
			ORDER BY used_at DESC NULLS LAST
			LIMIT 2
		`, musicEventID).Scan(&used).Error
		reasons := []string{"duplicate_scan", "duplicate_offline_scan"}
		for i, tk := range used {
			baseTime := now.Add(-15 * time.Minute)
			if tk.UsedAt != nil {
				baseTime = *tk.UsedAt
			}
			_ = db.WithContext(ctx).Exec(`
				INSERT INTO check_in_conflicts
					(ticket_id, event_id, scanner_id, attempted_at, existing_checked_in_at, existing_scanner_id, reason)
				VALUES (?, ?, ?, ?, ?, ?, ?)
			`, tk.ID, musicEventID, scannerUserID, baseTime.Add(time.Duration(i+3)*time.Minute), baseTime, tk.UsedBy, reasons[i%len(reasons)]).Error
		}
	}
}

// Command seed loads deterministic demo data for local development and demos.
// It is idempotent by default: existing users/events/ticket types are left intact.
//
// Admins are intentionally NOT created here. Use `cmd/admin` for that.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/brothers-it/ticket-platform/api/internal/application"
	"github.com/brothers-it/ticket-platform/api/internal/domain"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/db"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/payment"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/persistence/postgres"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/persistence/postgres/model"
	"github.com/brothers-it/ticket-platform/api/migrations"
	"github.com/brothers-it/ticket-platform/api/pkg/config"
	"github.com/brothers-it/ticket-platform/api/pkg/crypto"
	"github.com/brothers-it/ticket-platform/api/pkg/logger"
	"github.com/brothers-it/ticket-platform/api/internal/worker"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const demoPassword = "Password123!"

func main() {
	clean := flag.Bool("clean", false, "truncate all domain tables before seeding")
	force := flag.Bool("force", false, "allow seeding when APP_ENV=production")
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
	if _, err := ensureUser(ctx, dbConn.DB, hash, "Meron Kassahun", "attendee2@ticketflow.local", domain.RoleAttendee, nil); err != nil {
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
	musicEventID, err := ensureEvent(ctx, dbConn.DB, profileID, organizer.ID, eventSeed{
		Title:       "Addis Music Festival 2026",
		Slug:        "addis-music-festival-2026",
		Description: "A full-day celebration of Ethiopian and East African music at Millennium Hall.",
		Category:    domain.CategoryConcert,
		Venue:       "Millennium Hall, Addis Ababa",
		StartAt:     now.AddDate(0, 1, 10),
		EndAt:       now.AddDate(0, 1, 10).Add(8 * time.Hour),
		Status:      domain.EventPublished,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("failed to seed music event")
	}
	confEventID, err := ensureEvent(ctx, dbConn.DB, profileID, organizer.ID, eventSeed{
		Title:       "East Africa Tech Conference",
		Slug:        "east-africa-tech-conference-2026",
		Description: "Two days of engineering talks, workshops, and hiring across East Africa.",
		Category:    domain.CategoryConference,
		Venue:       "Skylight Hotel, Addis Ababa",
		StartAt:     now.AddDate(0, 2, 3),
		EndAt:       now.AddDate(0, 2, 5),
		Status:      domain.EventPublished,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("failed to seed conference event")
	}
	if _, err := ensureEvent(ctx, dbConn.DB, profileID, organizer.ID, eventSeed{
		Title:       "Street Photography Workshop",
		Slug:        "street-photography-workshop-2026",
		Description: "Draft event used to demonstrate the organizer publishing workflow.",
		Category:    domain.CategoryWorkshop,
		Venue:       "Meskel Square, Addis Ababa",
		StartAt:     now.AddDate(0, 3, 1),
		EndAt:       now.AddDate(0, 3, 1).Add(4 * time.Hour),
		Status:      domain.EventDraft,
	}); err != nil {
		log.Fatal().Err(err).Msg("failed to seed draft event")
	}

	ticketTypes := []ticketTypeSeed{
		{EventID: musicEventID, Name: "Regular", PriceMinor: 75000, Quantity: 500, MaxPerOrder: 6, Description: "General admission"},
		{EventID: musicEventID, Name: "VIP", PriceMinor: 200000, Quantity: 100, MaxPerOrder: 4, Description: "Front-stage access and lounge"},
		{EventID: confEventID, Name: "Early Bird", PriceMinor: 120000, Quantity: 150, MaxPerOrder: 5, Description: "Limited early pricing"},
		{EventID: confEventID, Name: "Regular", PriceMinor: 180000, Quantity: 300, MaxPerOrder: 6, Description: "Standard conference pass"},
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

	if err := dbConn.DB.Exec(`
		INSERT INTO organizer_balances (organizer_id, currency)
		VALUES (?, ?)
		ON CONFLICT (organizer_id) DO NOTHING
	`, profileID, cfg.Platform.Currency).Error; err != nil {
		log.Fatal().Err(err).Msg("failed to seed organizer balance")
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
		dbConn.DB, encSecret,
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
		dbConn.DB,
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
	}

	musicRegularID, foundRegular, _ := lookupUUID(ctx, dbConn.DB, `SELECT id::text FROM ticket_types WHERE event_id = ? AND name = 'Regular'`, musicEventID)
	if foundRegular {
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

		posKey := "seed-pos-sale-1"
		walkIn := "Dawit Walk-in"
		_, _ = bookingUC.CreatePOSSale(ctx, posUser.ID, domain.RolePOS, application.CreatePOSSaleInput{
			EventID:        musicEventID,
			TicketTypeID:   musicRegularID,
			Quantity:       1,
			IdempotencyKey: &posKey,
			CustomerName:   &walkIn,
		})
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
	Title       string
	Slug        string
	Description string
	Category    domain.EventCategory
	Venue       string
	StartAt     time.Time
	EndAt       time.Time
	Status      domain.EventStatus
}

type ticketTypeSeed struct {
	EventID     uuid.UUID
	Name        string
	Description string
	PriceMinor  int64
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

	id = uuid.New()
	var rawID string
	var publishedAt any
	if seed.Status == domain.EventPublished {
		publishedAt = time.Now().UTC()
	}
	err = db.WithContext(ctx).Exec(`
		INSERT INTO events (id, organizer_id, title, slug, description, category, venue, start_at, end_at, status, published_at, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (slug) DO NOTHING
	`, id, organizerID, seed.Title, seed.Slug, seed.Description, string(seed.Category), seed.Venue, seed.StartAt, seed.EndAt, string(seed.Status), publishedAt, createdBy).Error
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

	return db.WithContext(ctx).Exec(`
		INSERT INTO ticket_types (id, event_id, name, description, price_minor, quantity_total, sale_start, sale_end, max_per_order)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (event_id, name) DO NOTHING
	`, uuid.New(), seed.EventID, seed.Name, seed.Description, seed.PriceMinor, seed.Quantity, now.Add(-30*24*time.Hour), now.AddDate(0, 6, 0), seed.MaxPerOrder).Error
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

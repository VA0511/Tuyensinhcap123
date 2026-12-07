package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
)

var (
	ErrAccountNotFound = errors.New("account not found")
	ErrSessionNotFound = errors.New("session not found")
)

type AccountRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Account, error)
	GetByUsername(ctx context.Context, username string) (*entity.Account, error)
	GetByEmail(ctx context.Context, email string) (*entity.Account, error)
	Create(ctx context.Context, account *entity.Account) error
	Update(ctx context.Context, account *entity.Account) error
	UpdateLastLogin(ctx context.Context, id uuid.UUID) error
	GetRoles(ctx context.Context, accountID uuid.UUID) ([]entity.AccountRole, error)
	ListActiveProvinces(ctx context.Context) ([]entity.Province, error)
	GetByIDs(ctx context.Context, accountIDs []uuid.UUID) ([]entity.Account, error)
	AddRole(ctx context.Context, role *entity.AccountRole) error
}

type SessionRepository interface {
	Create(ctx context.Context, session *entity.Session) error
	GetByTokenHash(ctx context.Context, tokenHash []byte) (*entity.Session, error)
	Revoke(ctx context.Context, tokenHash []byte) error
	RevokeAllForAccount(ctx context.Context, accountID uuid.UUID) error
	DeleteExpired(ctx context.Context) error
}

type accountRepository struct {
	db *pgxpool.Pool
}

func NewAccountRepository(db *pgxpool.Pool) AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Account, error) {
	query := `
		SELECT id, username, email, password_hash, display_name, phone, status,
		       email_verified_at, last_login_at, created_at, updated_at
		FROM core.accounts
		WHERE id = $1
	`
	var acc entity.Account
	err := r.db.QueryRow(ctx, query, id).Scan(
		&acc.ID, &acc.Username, &acc.Email, &acc.PasswordHash, &acc.DisplayName,
		&acc.Phone, &acc.Status, &acc.EmailVerifiedAt, &acc.LastLoginAt,
		&acc.CreatedAt, &acc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}
	return &acc, nil
}

func (r *accountRepository) GetByIDs(ctx context.Context, accountIDs []uuid.UUID) ([]entity.Account, error) {
	if len(accountIDs) == 0 {
		return []entity.Account{}, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, username, email, display_name, phone, status, created_at, updated_at
		FROM core.accounts
		WHERE id = ANY($1::uuid[])
		ORDER BY display_name, username
	`, accountIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	accounts := make([]entity.Account, 0)
	for rows.Next() {
		var account entity.Account
		if err := rows.Scan(
			&account.ID, &account.Username, &account.Email, &account.DisplayName,
			&account.Phone, &account.Status, &account.CreatedAt, &account.UpdatedAt,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}
	return accounts, rows.Err()
}

func (r *accountRepository) GetByUsername(ctx context.Context, username string) (*entity.Account, error) {
	query := `
		SELECT id, username, email, password_hash, display_name, phone, status,
		       email_verified_at, last_login_at, created_at, updated_at
		FROM core.accounts
		WHERE LOWER(username) = LOWER($1)
	`
	var acc entity.Account
	err := r.db.QueryRow(ctx, query, username).Scan(
		&acc.ID, &acc.Username, &acc.Email, &acc.PasswordHash, &acc.DisplayName,
		&acc.Phone, &acc.Status, &acc.EmailVerifiedAt, &acc.LastLoginAt,
		&acc.CreatedAt, &acc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}
	return &acc, nil
}

func (r *accountRepository) GetByEmail(ctx context.Context, email string) (*entity.Account, error) {
	query := `
		SELECT id, username, email, password_hash, display_name, phone, status,
		       email_verified_at, last_login_at, created_at, updated_at
		FROM core.accounts
		WHERE LOWER(email) = LOWER($1)
	`
	var acc entity.Account
	err := r.db.QueryRow(ctx, query, email).Scan(
		&acc.ID, &acc.Username, &acc.Email, &acc.PasswordHash, &acc.DisplayName,
		&acc.Phone, &acc.Status, &acc.EmailVerifiedAt, &acc.LastLoginAt,
		&acc.CreatedAt, &acc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}
	return &acc, nil
}

func (r *accountRepository) Create(ctx context.Context, account *entity.Account) error {
	query := `
		INSERT INTO core.accounts (username, email, password_hash, display_name, phone, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(ctx, query,
		account.Username, account.Email, account.PasswordHash,
		account.DisplayName, account.Phone, account.Status,
	).Scan(&account.ID, &account.CreatedAt, &account.UpdatedAt)
}

func (r *accountRepository) Update(ctx context.Context, account *entity.Account) error {
	query := `
		UPDATE core.accounts
		SET username = $2, email = $3, display_name = $4, phone = $5,
		    status = $6, email_verified_at = $7, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`
	return r.db.QueryRow(ctx, query,
		account.ID, account.Username, account.Email, account.DisplayName,
		account.Phone, account.Status, account.EmailVerifiedAt,
	).Scan(&account.UpdatedAt)
}

func (r *accountRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE core.accounts SET last_login_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *accountRepository) GetRoles(ctx context.Context, accountID uuid.UUID) ([]entity.AccountRole, error) {
	query := `
		SELECT id, account_id, role_code, scope, province_code, assigned_by, assigned_at, expires_at
		FROM core.account_roles
		WHERE account_id = $1 AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY assigned_at DESC
	`
	rows, err := r.db.Query(ctx, query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []entity.AccountRole
	for rows.Next() {
		var role entity.AccountRole
		if err := rows.Scan(
			&role.ID, &role.AccountID, &role.RoleCode, &role.Scope,
			&role.ProvinceCode, &role.AssignedBy, &role.AssignedAt, &role.ExpiresAt,
		); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func (r *accountRepository) ListActiveProvinces(ctx context.Context) ([]entity.Province, error) {
	rows, err := r.db.Query(ctx, `
		SELECT province.province_code, province.province_name
		FROM core.provinces province
		JOIN core.province_databases database
		  ON database.province_code = province.province_code
		WHERE province.is_active = TRUE
		  AND database.status = 'active'
		ORDER BY province.province_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	provinces := make([]entity.Province, 0)
	for rows.Next() {
		var province entity.Province
		if err := rows.Scan(&province.Code, &province.Name); err != nil {
			return nil, err
		}
		provinces = append(provinces, province)
	}
	return provinces, rows.Err()
}

func (r *accountRepository) AddRole(ctx context.Context, role *entity.AccountRole) error {
	query := `
		INSERT INTO core.account_roles (account_id, role_code, scope, province_code, assigned_by, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, assigned_at
	`
	return r.db.QueryRow(ctx, query,
		role.AccountID, role.RoleCode, role.Scope,
		role.ProvinceCode, role.AssignedBy, role.ExpiresAt,
	).Scan(&role.ID, &role.AssignedAt)
}

type sessionRepository struct {
	db *pgxpool.Pool
}

func NewSessionRepository(db *pgxpool.Pool) SessionRepository {
	return &sessionRepository{db: db}
}

func (r *sessionRepository) Create(ctx context.Context, session *entity.Session) error {
	query := `
		INSERT INTO core.sessions (account_id, token_hash, province_code, expires_at, ip_address, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`
	return r.db.QueryRow(ctx, query,
		session.AccountID, session.TokenHash, session.ProvinceCode, session.ExpiresAt,
		session.IPAddress, session.UserAgent,
	).Scan(&session.ID, &session.CreatedAt)
}

func (r *sessionRepository) GetByTokenHash(ctx context.Context, tokenHash []byte) (*entity.Session, error) {
	query := `
		SELECT id, account_id, token_hash, province_code, created_at, expires_at, revoked_at,
		       ip_address::TEXT, user_agent
		FROM core.sessions
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()
	`
	var session entity.Session
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(
		&session.ID, &session.AccountID, &session.TokenHash,
		&session.ProvinceCode,
		&session.CreatedAt, &session.ExpiresAt, &session.RevokedAt,
		&session.IPAddress, &session.UserAgent,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}
	return &session, nil
}

func (r *sessionRepository) Revoke(ctx context.Context, tokenHash []byte) error {
	query := `UPDATE core.sessions SET revoked_at = NOW() WHERE token_hash = $1`
	_, err := r.db.Exec(ctx, query, tokenHash)
	return err
}

func (r *sessionRepository) RevokeAllForAccount(ctx context.Context, accountID uuid.UUID) error {
	query := `UPDATE core.sessions SET revoked_at = NOW() WHERE account_id = $1 AND revoked_at IS NULL`
	_, err := r.db.Exec(ctx, query, accountID)
	return err
}

func (r *sessionRepository) DeleteExpired(ctx context.Context) error {
	query := `DELETE FROM core.sessions WHERE expires_at < NOW() OR revoked_at IS NOT NULL`
	_, err := r.db.Exec(ctx, query)
	return err
}

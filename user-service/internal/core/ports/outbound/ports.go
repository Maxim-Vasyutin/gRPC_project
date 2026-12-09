package outbound

import (
	"context"

	"user-service/internal/core/domain"
	"user-service/internal/core/dto"
)

type RegisterUserRepository interface {
	//Проверка наличия email
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	//Сохранения пользователя в бд
	Save(ctx context.Context, user domain.User) error
}

type LoginUserRepository interface {
	//Вытащить пользователя по логину
	GetByLogin(ctx context.Context, login string) (domain.User, error)
	//Вытащить пользователя по почте
	GetByEmail(ctx context.Context, email string) (domain.User, error)
}

type ProfileUserRepository interface {
	//Взять пользователя по ID
	GetByID(ctx context.Context, id string) (domain.User, error)
}

type PasswordHasher interface {
	//Хэширование пароля
	Hash(password string) (string, error)
	//Верификация пароля и хэша
	Verify(password, hash string) error
}

type PasswordUserRepository interface {
	GetByID(ctx context.Context, id string) (domain.User, error)
	UpdatePassword(ctx context.Context, id string, passwordHash string) error
}

type IDGenerator interface {
	//Генерация ID нового пользователя
	NewID() string
}

type TokenIssuer interface {
	//Генерация пары токенов
	Issue(userID string) (dto.TokenPair, error)
}

type TokenVerifier interface {
	Verify(accessToken string) (userID string, err error) 
}

type SessionRepository interface {
	//Сохранение сессию
	Store(ctx context.Context, session domain.Session) error
	//Перезапись старой сессии
	Replace(ctx context.Context, oldRefreshToken string, newSession domain.Session) error
	//Поиск сессии по рефреш-токену
	FindByRefreshToken(ctx context.Context, refreshToken string) (domain.Session, error)
	//Отзыв сессии
	RevokeByRefreshToken(ctx context.Context, refreshToken string) error
}

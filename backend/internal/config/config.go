package config

// EarlyWarning & MiniPacket constants centralized per ARCHITECTURE.md.
const (
	MiniPacketDailyLimitFree = 2
	MiniPacketDailyLimitVIP  = 20

	EarlyWarningInactiveDays    = 7
	EarlyWarningScoreDropPoints = 15
	EarlyWarningFailedPGStreak  = 2
)

// Config holds application environment configuration.
type Config struct {
	AppEnv      string
	AppPort     string
	CORSOrigin  string
	DatabaseURL string
	RedisURL    string
	JWTSecret   string
}

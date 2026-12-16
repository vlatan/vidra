package gemini

import (
	"context"
	"fmt"
	"time"

	_ "time/tzdata" // embed the timezone database into the binary

	"github.com/vlatan/vidra/internal/drivers/rdb"
)

type DailyLimitError struct {
	msg string
}

func (e *DailyLimitError) Error() string {
	return e.msg
}

type MinuteLimitError struct {
	msg string
}

func (e *MinuteLimitError) Error() string {
	return e.msg
}

type GeminiLimiter struct {
	rdb   *rdb.Service
	name  string
	quota *quota
	loc   *time.Location
}

// NewLimiter creates new Gemini limiter
func NewLimiter(rdb *rdb.Service, name, timezone string, quota *quota) (*GeminiLimiter, error) {

	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, err
	}

	return &GeminiLimiter{rdb, name, quota, loc}, nil
}

// ConsumeQuota attempts to consume 1 request from the daily and minute buckets.
// It returns a sentinel error if any of the quotas are full.
func (gl *GeminiLimiter) ConsumeQuota(ctx context.Context) error {

	// Redis keys
	rpmKey, rpdKey := gl.redisKeys()

	// Atomic check using a Pipeline
	pipe := gl.rdb.Client.Pipeline()
	minuteIncr := pipe.Incr(ctx, rpmKey)
	pipe.Expire(ctx, rpmKey, 65*time.Second) // slightly over a minute

	// Calculate TTL for the Daily Reset (RPD)
	now := time.Now().In(gl.loc)
	nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, gl.loc)
	ttlDaily := time.Until(nextMidnight)

	dailyIncr := pipe.Incr(ctx, rpdKey)
	pipe.Expire(ctx, rpdKey, ttlDaily)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("redis failure while consuming quota: %w", err)
	}

	// Verify against the RPD limit first
	if dailyIncr.Val() > gl.quota.rpd {
		return &DailyLimitError{
			fmt.Sprintf("daily limit (%d RPD) reached", gl.quota.rpd),
		}
	}

	// Verify against the RPM limit
	if minuteIncr.Val() > gl.quota.rpm {
		return &MinuteLimitError{
			fmt.Sprintf("minute limit (%d RPM) reached", gl.quota.rpm),
		}
	}

	return nil
}

// Exhausted returns true if the daily limit has already been hit.
func (gl *GeminiLimiter) Exhausted(ctx context.Context) bool {
	_, rpdKey := gl.redisKeys()
	val, err := gl.rdb.Client.Get(ctx, rpdKey).Int64()
	if err != nil {
		return false
	}

	return val >= gl.quota.rpd
}

// redisKeys returns rpm and rpd Redis keys in that order.
func (gl *GeminiLimiter) redisKeys() (string, string) {
	now := time.Now().In(gl.loc)
	rpmKey := gl.name + ":rpm:" + now.Format("2006-01-02-15-04")
	rpdKey := gl.name + ":rpd:" + now.Format("2006-01-02")
	return rpmKey, rpdKey
}

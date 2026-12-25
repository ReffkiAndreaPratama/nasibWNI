package queue

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	JobAutoSubmit     = "AUTO_SUBMIT_TRYOUT"
	JobNotification   = "NOTIFICATION_FANOUT"
	JobTrending       = "TRENDING_REFRESH"
	JobSendEmail      = "SEND_EMAIL"
	JobCounterReconcile = "COUNTER_RECONCILE"
	JobDailyRollup    = "DAILY_ROLLUP"
	QueueKey          = "nasibwni:jobs"
	DelayedKey        = "nasibwni:jobs:delayed"
)

type Job struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type Queue struct{ R *redis.Client }

func (q Queue) Enqueue(ctx context.Context, job Job, delay time.Duration) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	if delay > 0 {
		return q.R.ZAdd(ctx, DelayedKey, redis.Z{Score: float64(time.Now().Add(delay).UnixMilli()), Member: data}).Err()
	}
	return q.R.LPush(ctx, QueueKey, data).Err()
}

// BRPOP blocking pop; worker memanggil ini dalam loop.
func (q Queue) Pop(ctx context.Context, timeout time.Duration) (*Job, error) {
	res, err := q.R.BRPop(ctx, timeout, QueueKey).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var job Job
	if err := json.Unmarshal([]byte(res[1]), &job); err != nil {
		return nil, err
	}
	return &job, nil
}

// MoveDue memindahkan job terjadwal (mis. auto-submit saat expires_at) ke queue utama.
func (q Queue) MoveDue(ctx context.Context) error {
	now := float64(time.Now().UnixMilli())
	maxScore := strconv.FormatFloat(now, 'f', -1, 64)
	items, err := q.R.ZRangeByScore(ctx, DelayedKey, &redis.ZRangeBy{Min: "-inf", Max: maxScore, Count: 100}).Result()
	if err != nil || len(items) == 0 {
		return err
	}
	for _, item := range items {
		if err := q.R.LPush(ctx, QueueKey, item).Err(); err != nil {
			return err
		}
		if err := q.R.ZRem(ctx, DelayedKey, item).Err(); err != nil {
			return err
		}
	}
	return nil
}

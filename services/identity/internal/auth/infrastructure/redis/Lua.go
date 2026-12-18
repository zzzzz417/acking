package authredis

import "github.com/redis/go-redis/v9"

var (
	// storeCodeScript consumes KEYS[1] only when its value matches ARGV[1].
	// It returns the deletion count (0 or 1), with comparison and deletion executed atomically.
	storeCodeScript *redis.Script = redis.NewScript(`
		local value = redis.call("GET", KEYS[1])
		if value ~= ARGV[1] then
			return 0
		end
		return redis.call("DEL", KEYS[1])
	`)

	// tryLockScript sets KEYS[1] to ARGV[1] with a PX TTL of ARGV[2] only when the key is absent.
	// It returns 1 when the lock is acquired and 0 when another holder owns it.
	tryLockScript *redis.Script = redis.NewScript(`
		if redis.call("SET", KEYS[1], ARGV[1], 'NX', 'PX', ARGV[2]) then
			return 1
		else
			return 0
		end
	`)

	// unlockScript deletes KEYS[1] only when its value equals the holder token ARGV[1].
	// It returns 1 when the lock is released and 0 when it expired or belongs to another holder.
	unlockScript *redis.Script = redis.NewScript(`
		if redis.call("GET", KEYS[1]) == ARGV[1] then
			redis.call("DEL", KEYS[1])
			return 1	
		else
			return 0
		end
	`)

	// initTokensVersionScript returns the current tokens version stored in KEYS[1].
	// When the key is absent it stores ARGV[1] with an EX TTL of ARGV[2] seconds and returns ARGV[1].
	// When the key exists with a remaining TTL below ARGV[2], the TTL is extended to ARGV[2] so the
	// version outlives every session and refresh token issued against it.
	initTokensVersionScript *redis.Script = redis.NewScript(`
		local value = redis.call("GET", KEYS[1])
		if not value then
			redis.call("SET", KEYS[1], ARGV[1], "EX", ARGV[2])
			return ARGV[1]
		end
		if redis.call("TTL", KEYS[1]) < tonumber(ARGV[2]) then
			redis.call("EXPIRE", KEYS[1], ARGV[2])
		end
		return value
	`)
)

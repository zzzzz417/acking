package authredis

import "github.com/redis/go-redis/v9"

var (
	// storeCodeScript consumes KEYS[1] atomically when its value matches ARGV[1], deleting both
	// the code key and its failed-attempt counter KEYS[2]. When KEYS[1] exists but does not match
	// ARGV[1], it increments KEYS[2] and destroys both keys once failed attempts reach ARGV[2].
	// It returns 1 on a match and 0 when absent, expired, or mismatched.
	storeCodeScript *redis.Script = redis.NewScript(`
		local value = redis.call("GET", KEYS[1])
		if not value then
			return 0
		end
		if value == ARGV[1] then
			redis.call("DEL", KEYS[1], KEYS[2])
			return 1
		end
		local maxAttempts = tonumber(ARGV[2])
		if maxAttempts and maxAttempts > 0 then
			local attempts = redis.call("INCR", KEYS[2])
			local pttl = redis.call("PTTL", KEYS[1])
			if pttl > 0 then
				redis.call("PEXPIRE", KEYS[2], pttl)
			end
			if attempts >= maxAttempts then
				redis.call("DEL", KEYS[1], KEYS[2])
			end
		end
		return 0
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

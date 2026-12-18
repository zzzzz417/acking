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
)

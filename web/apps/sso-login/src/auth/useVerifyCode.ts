import { onUnmounted, ref } from 'vue'
import { sendEmailVerifyCode } from '@/api/auth'
import type { VerifyCodeScene } from '@/api/auth'
import { sendCodeErrorMessage } from '@/auth/validation'

const COOLDOWN_SECONDS = 60

/**
 * Success hints per scene. The backend answers 200 for unregistered emails in the `login`
 * and `password` scenes to prevent account enumeration, so those hints must not claim
 * that a code was definitely sent. A 200 only confirms that delivery was queued.
 */
const SENT_HINTS: Record<VerifyCodeScene, string> = {
  register: '验证码已发送至邮箱，5 分钟内有效',
  login: '若该邮箱已注册，验证码将发送至邮箱，5 分钟内有效',
  password: '若该邮箱已注册，验证码将发送至邮箱，5 分钟内有效',
}

/**
 * Manages sending an email verification code and the 60-second resend cooldown for one
 * authentication scene. Automatically clears the interval when the caller unmounts.
 */
export function useVerifyCode(scene: VerifyCodeScene) {
  const sending = ref(false)
  const cooldown = ref(0)
  const hint = ref('')
  const error = ref('')

  let timer: ReturnType<typeof setInterval> | undefined

  function stopTimer(): void {
    if (timer !== undefined) {
      clearInterval(timer)
      timer = undefined
    }
  }

  function startCooldown(): void {
    stopTimer()
    cooldown.value = COOLDOWN_SECONDS
    timer = setInterval(() => {
      if (cooldown.value <= 1) {
        cooldown.value = 0
        stopTimer()
        return
      }
      cooldown.value -= 1
    }, 1000)
  }

  async function send(email: string): Promise<boolean> {
    if (sending.value || cooldown.value > 0) return false
    sending.value = true
    hint.value = ''
    error.value = ''
    try {
      await sendEmailVerifyCode(scene, email.trim())
      hint.value = SENT_HINTS[scene]
      startCooldown()
      return true
    } catch (err) {
      error.value = sendCodeErrorMessage(err)
      return false
    } finally {
      sending.value = false
    }
  }

  function clearFeedback(): void {
    hint.value = ''
    error.value = ''
  }

  onUnmounted(stopTimer)

  return {
    sending,
    cooldown,
    hint,
    error,
    send,
    clearFeedback,
  }
}

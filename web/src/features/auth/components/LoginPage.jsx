import { useState } from 'react'
import VisibilityOffOutlinedIcon from '@mui/icons-material/VisibilityOffOutlined'
import VisibilityOutlinedIcon from '@mui/icons-material/VisibilityOutlined'

import { zh } from '@/utils/i18n'
import { getErrorMessage } from '@/utils/errors'

export default function LoginPage({ onLogin, checkError = '', onRetry }) {
  const [password, setPassword] = useState('')
  const [passwordVisible, setPasswordVisible] = useState(false)
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const handleSubmit = async (event) => {
    event.preventDefault()
    if (!password) return
    setError('')
    setSubmitting(true)
    try {
      await onLogin(password)
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <main className="flex min-h-screen items-center justify-center bg-gradient-to-br from-zinc-100 via-white to-zinc-200 px-4 dark:from-ui-muted dark:via-ui-surface dark:to-ui-hover">
      <section className="w-full max-w-md rounded-[28px] border border-white/80 bg-white/90 p-8 shadow-2xl shadow-zinc-300/50 backdrop-blur dark:border-ui-border dark:bg-ui-surface/90 dark:shadow-black/20">
        <div className="mb-8 text-center">
          <div className="text-3xl font-bold tracking-tight text-zinc-900 dark:text-ui-text">
            考勤系统
          </div>
          <p className="mt-2 text-sm text-zinc-500 dark:text-ui-faint">
            {zh('请输入密码继续', 'Enter your password to continue')}
          </p>
        </div>

        {checkError ? (
          <div className="mb-4 rounded-xl border border-amber-200 bg-amber-50 p-3 text-sm text-amber-700 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-300">
            <div>{checkError}</div>
            <button type="button" onClick={onRetry} className="mt-2 font-medium underline">
              {zh('重新连接', 'Retry')}
            </button>
          </div>
        ) : null}

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label
              htmlFor="login-password"
              className="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-ui-secondary"
            >
              {zh('密码', 'Password')}
            </label>
            <div className="relative">
              <input
                id="login-password"
                type={passwordVisible ? 'text' : 'password'}
                autoComplete="current-password"
                value={password}
                onChange={(event) => {
                  setPassword(event.target.value)
                  setError('')
                }}
                className="form-field w-full rounded-xl border border-zinc-200 bg-white py-2.5 pl-3 pr-11 text-zinc-900 outline-none transition focus:border-blue-500 focus:ring-2 focus:ring-blue-100"
              />
              <button
                type="button"
                onClick={() => setPasswordVisible((visible) => !visible)}
                className="absolute right-2 top-1/2 flex -translate-y-1/2 items-center justify-center rounded-md p-1 text-zinc-400 hover:bg-zinc-100 hover:text-zinc-700 dark:text-ui-faint dark:hover:bg-ui-hover dark:hover:text-ui-secondary"
                aria-label={
                  passwordVisible
                    ? zh('隐藏密码', 'Hide password')
                    : zh('显示密码', 'Show password')
                }
              >
                {passwordVisible ? (
                  <VisibilityOutlinedIcon fontSize="small" aria-hidden="true" />
                ) : (
                  <VisibilityOffOutlinedIcon fontSize="small" aria-hidden="true" />
                )}
              </button>
            </div>
          </div>
          {error ? <div className="text-sm text-red-600 dark:text-red-300">{error}</div> : null}
          <button
            type="submit"
            disabled={submitting || !password}
            className="w-full rounded-xl bg-ui-primary px-4 py-2.5 font-medium text-white transition hover:bg-ui-primary-hover disabled:cursor-not-allowed disabled:opacity-60"
          >
            {submitting ? zh('登录中…', 'Signing in...') : zh('登录', 'Sign in')}
          </button>
        </form>

      </section>
    </main>
  )
}

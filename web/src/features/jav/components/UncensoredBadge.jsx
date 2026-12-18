import { zh } from '@/utils/i18n'

// state: 'uncensored' (rose) or 'decrypted' (amber); default keeps the
// historical look for aggregate call sites that have no per-item state.
export default function UncensoredBadge({ portrait = false, state = 'uncensored' }) {
  const decrypted = state === 'decrypted'
  return (
    <span
      className={`whitespace-nowrap rounded px-1 py-1 font-medium leading-none [text-box:trim-both_cap_alphabetic] ${
        decrypted
          ? 'bg-amber-100 text-amber-700 dark:bg-amber-900 dark:text-amber-300'
          : 'bg-rose-100 text-rose-700 dark:bg-rose-900 dark:text-rose-300'
      } ${portrait ? 'text-[10px]' : 'text-[12px]'}`}
    >
      {decrypted ? zh('破解', 'Decrypted') : zh('无码', 'Uncensored')}
    </span>
  )
}

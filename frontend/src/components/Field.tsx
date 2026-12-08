import { forwardRef, useId, type InputHTMLAttributes, type TextareaHTMLAttributes } from 'react'

interface Umum {
  label: string
  galat?: string
  bantuan?: string
}

function Bungkus({ id, label, galat, bantuan, children }: Umum & { id: string; children: React.ReactNode }) {
  return (
    <div className="flex flex-col gap-1">
      <label htmlFor={id} className="text-base font-medium text-utama">
        {label}
      </label>
      {children}
      {bantuan && !galat && (
        <p id={`${id}-bantuan`} className="text-sm text-teks-redup">
          {bantuan}
        </p>
      )}
      {galat && (
        <p id={`${id}-galat`} role="alert" className="text-sm text-galat-teks">
          {galat}
        </p>
      )}
    </div>
  )
}

const kelas = (g?: string) =>
  `w-full rounded-lg border bg-white px-3 py-2 text-base ${g ? 'border-bahaya' : 'border-garis'} disabled:bg-nonaktif-bg disabled:text-nonaktif-teks`

export const Isian = forwardRef<HTMLInputElement, Umum & InputHTMLAttributes<HTMLInputElement>>(
  function Isian({ label, galat, bantuan, ...rest }, ref) {
    const id = useId()
    return (
      <Bungkus id={id} label={label} galat={galat} bantuan={bantuan}>
        <input
          ref={ref}
          id={id}
          aria-invalid={galat ? true : undefined}
          aria-describedby={galat ? `${id}-galat` : bantuan ? `${id}-bantuan` : undefined}
          className={kelas(galat)}
          {...rest}
        />
      </Bungkus>
    )
  },
)

export const AreaTeks = forwardRef<HTMLTextAreaElement, Umum & TextareaHTMLAttributes<HTMLTextAreaElement>>(
  function AreaTeks({ label, galat, bantuan, ...rest }, ref) {
    const id = useId()
    return (
      <Bungkus id={id} label={label} galat={galat} bantuan={bantuan}>
        <textarea
          ref={ref}
          id={id}
          rows={5}
          aria-invalid={galat ? true : undefined}
          aria-describedby={galat ? `${id}-galat` : bantuan ? `${id}-bantuan` : undefined}
          className={kelas(galat)}
          {...rest}
        />
      </Bungkus>
    )
  },
)

export function BrandMark({ size = 38, className = "" }) {
  return (
    <svg
      className={`brand-mark-svg ${className}`}
      width={size}
      height={(size * 108) / 100}
      viewBox="0 0 100 108"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
    >
      <defs>
        <linearGradient id="brandMarkGradient" x1="50" y1="4" x2="54" y2="100" gradientUnits="userSpaceOnUse">
          <stop offset="0" stopColor="#ff5966" />
          <stop offset="1" stopColor="#c81f2c" />
        </linearGradient>
      </defs>
      <path d="M18 4 L46 4 L54 100 Z" fill="url(#brandMarkGradient)" />
      <path d="M54 4 L82 4 L70 34 L58 28 Z" fill="url(#brandMarkGradient)" />
      <path d="M62 38 L88 44 L54 100 L44 48 Z" fill="url(#brandMarkGradient)" />
    </svg>
  );
}

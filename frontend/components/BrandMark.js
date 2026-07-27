export function BrandMark({ size = 38, className = "" }) {
  return (
    <img
      className={`brand-mark-image ${className}`}
      src="/images/brand/vinylstudio-mark.png"
      alt=""
      width={size}
      height={size}
      aria-hidden="true"
    />
  );
}

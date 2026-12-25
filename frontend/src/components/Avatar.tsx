export function Avatar({ name, large }: { name: string; large?: boolean }) {
  return (
    <span
      aria-hidden="true"
      className={`grid shrink-0 place-items-center rounded-full border-token-edge bg-token font-bold uppercase text-ink ${large ? "size-20 border-4 text-3xl" : "size-9 border-2"}`}
    >
      {[...name.trim()][0]}
    </span>
  );
}

export function PlaceholderPage({ title, text }: { title: string; text?: string }) {
  return (
    <div className="px-4 py-5">
      <h1 className="text-lg font-semibold md:text-2xl">{title}</h1>
      <p className="mt-1 text-sm text-muted-foreground">{text ?? "Em breve."}</p>
    </div>
  );
}

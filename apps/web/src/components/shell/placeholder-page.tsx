export function PlaceholderPage({ title, text }: { title: string; text?: string }) {
  return (
    <div className="px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <h1 className="font-display text-2xl font-bold tracking-[-0.015em] md:text-3xl">{title}</h1>
      <p className="mt-1 text-sm text-muted-foreground">{text ?? "Em breve."}</p>
    </div>
  );
}

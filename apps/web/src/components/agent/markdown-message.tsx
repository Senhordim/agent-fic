import type { ReactNode } from "react";
import Link from "next/link";
import ReactMarkdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import rehypeSanitize from "rehype-sanitize";

function SafeLink({
  href,
  children,
}: {
  href?: string;
  children?: ReactNode;
}) {
  const target = href ?? "";
  const isInternal = target.startsWith("/") && !target.startsWith("//");
  const className =
    "font-medium text-brand-text underline underline-offset-2 hover:brightness-95 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background rounded-sm";
  if (isInternal) {
    return (
      <Link href={target} className={className}>
        {children}
      </Link>
    );
  }
  return (
    <a href={target} target="_blank" rel="noopener noreferrer" className={className}>
      {children}
    </a>
  );
}

const components: Components = {
  p: ({ children }) => <p className="leading-relaxed">{children}</p>,
  a: ({ href, children }) => <SafeLink href={href}>{children}</SafeLink>,
  ul: ({ children }) => <ul className="list-disc space-y-1 pl-5">{children}</ul>,
  ol: ({ children }) => <ol className="list-decimal space-y-1 pl-5">{children}</ol>,
  li: ({ children }) => <li className="pl-0.5 marker:text-muted-foreground">{children}</li>,
  strong: ({ children }) => <strong className="font-semibold text-foreground">{children}</strong>,
  em: ({ children }) => <em className="italic">{children}</em>,
  del: ({ children }) => <del className="line-through opacity-80">{children}</del>,
  h1: ({ children }) => <h1 className="font-display text-lg font-bold">{children}</h1>,
  h2: ({ children }) => <h2 className="font-display text-base font-bold">{children}</h2>,
  h3: ({ children }) => <h3 className="font-display text-sm font-bold">{children}</h3>,
  h4: ({ children }) => <h4 className="font-display text-sm font-semibold">{children}</h4>,
  blockquote: ({ children }) => (
    <blockquote className="border-l-2 border-border pl-3 text-muted-foreground">
      {children}
    </blockquote>
  ),
  code: ({ children, className }) => (
    <code
      className={
        className
          ? "font-mono text-xs text-foreground"
          : "rounded bg-muted px-1 py-0.5 font-mono text-xs text-foreground"
      }
    >
      {children}
    </code>
  ),
  pre: ({ children }) => (
    <pre className="overflow-x-auto rounded-lg border border-border bg-muted p-3 font-mono text-xs [&_code]:bg-transparent [&_code]:p-0">
      {children}
    </pre>
  ),
  table: ({ children }) => (
    <div className="overflow-x-auto rounded-lg border border-border">
      <table className="w-full border-collapse text-xs">{children}</table>
    </div>
  ),
  thead: ({ children }) => <thead className="bg-muted">{children}</thead>,
  th: ({ children }) => (
    <th className="border-b border-border px-2.5 py-1.5 text-left font-semibold">{children}</th>
  ),
  td: ({ children }) => (
    <td className="border-b border-border px-2.5 py-1.5 align-top last:border-b-0">
      {children}
    </td>
  ),
  tr: ({ children }) => <tr className="last:[&_td]:border-b-0">{children}</tr>,
  hr: () => <hr className="my-3 border-border" />,
  img: ({ src, alt }) => {
    const url = typeof src === "string" ? src : "";
    const isLocal = url.startsWith("/") && !url.startsWith("//");
    if (!isLocal) {
      return (
        <span className="text-xs text-muted-foreground">
          {alt?.trim() ? `Imagem externa bloqueada: ${alt}` : "Imagem externa bloqueada"}
        </span>
      );
    }
    return (
      // eslint-disable-next-line @next/next/no-img-element
      <img src={url} alt={alt ?? ""} className="max-w-full rounded-md" />
    );
  },
};

export function MarkdownMessage({ text }: { text: string }) {
  return (
    <div className="min-w-0 space-y-2 break-words text-sm leading-relaxed text-foreground">
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        rehypePlugins={[rehypeSanitize]}
        components={components}
      >
        {text}
      </ReactMarkdown>
    </div>
  );
}

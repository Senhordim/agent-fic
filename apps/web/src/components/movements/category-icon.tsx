import {
  ArrowLeftRight,
  BookOpen,
  Car,
  Circle,
  Gamepad2,
  HeartPulse,
  Home,
  Landmark,
  PlusCircle,
  Repeat,
  ShoppingCart,
  Tag,
  TrendingUp,
  Wallet,
  type LucideIcon,
} from "lucide-react";

const CATEGORY_ICONS: Record<string, LucideIcon> = {
  wallet: Wallet,
  "plus-circle": PlusCircle,
  home: Home,
  "shopping-cart": ShoppingCart,
  car: Car,
  "heart-pulse": HeartPulse,
  "book-open": BookOpen,
  "gamepad-2": Gamepad2,
  repeat: Repeat,
  landmark: Landmark,
  circle: Circle,
  tag: Tag,
};

export function CategoryIcon({
  icon,
  classification,
  className,
}: {
  icon?: string | null;
  classification?: string | null;
  className?: string;
}) {
  if (icon) {
    const Icon = CATEGORY_ICONS[icon];
    if (Icon) return <Icon className={className} aria-hidden="true" />;
  }
  if (classification === "transfer") {
    return <ArrowLeftRight className={className} aria-hidden="true" />;
  }
  if (classification === "investment") {
    return <TrendingUp className={className} aria-hidden="true" />;
  }
  return <Tag className={className} aria-hidden="true" />;
}

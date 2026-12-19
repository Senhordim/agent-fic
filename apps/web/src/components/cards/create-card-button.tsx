"use client";

import { useState } from "react";
import { Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { BankAccount } from "@/lib/types";
import { CardFormSheet } from "@/components/cards/card-form-sheet";

export function CreateCardButton({ accounts }: { accounts: BankAccount[] }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button className="h-11" onClick={() => setOpen(true)}>
        <Plus className="size-4" aria-hidden="true" /> Novo cartão
      </Button>
      {open && (
        <CardFormSheet open={open} onOpenChange={setOpen} card={null} accounts={accounts} />
      )}
    </>
  );
}

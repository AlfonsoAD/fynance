<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { inCurrency } from '@/lib/bills';
import { debtNote, debtStatus } from '@/lib/debts';
import type { Debt } from '@/types';

defineProps<{ debt: Debt; href: string }>();
</script>

<template>
    <li class="border-b border-line">
        <Link :href="href" class="group block py-3.5">
            <span class="flex items-baseline justify-between gap-4 font-semibold">
                <span class="min-w-0 wrap-anywhere group-hover:underline">{{ debt.name }}</span>
                <span class="shrink-0 tabular-nums">{{ debtStatus(debt) }}</span>
            </span>
            <span class="mt-2 block h-2.5 bg-wash" aria-hidden="true">
                <span class="block h-full bg-space" :style="{ width: `${debt.percent}%` }" />
            </span>
            <span class="mt-1.5 block text-[15px] text-muted tabular-nums"
                >{{ debt.percent }}% pagado de {{ inCurrency(debt.principal, debt.currency) }}</span
            >
            <span v-if="debtNote(debt)" class="block text-[15px] text-muted tabular-nums">{{ debtNote(debt) }}</span>
        </Link>
    </li>
</template>

<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { goalNote, goalStatus } from '@/lib/goals';
import { formatMoney } from '@/lib/money';
import type { Goal } from '@/types';

defineProps<{ goal: Goal; href: string; today: string }>();
</script>

<template>
    <li class="border-b border-line">
        <Link :href="href" class="group block py-3.5">
            <span class="flex items-baseline justify-between gap-4 font-semibold">
                <span class="min-w-0 wrap-anywhere group-hover:underline">{{ goal.name }}</span>
                <span class="shrink-0 tabular-nums">{{ goalStatus(goal) }}</span>
            </span>
            <span class="mt-2 block h-2.5 bg-wash" aria-hidden="true">
                <span class="block h-full bg-space" :style="{ width: `${goal.percent}%` }" />
            </span>
            <span class="mt-1.5 block text-[15px] text-muted tabular-nums">
                {{ formatMoney(goal.saved) }} de {{ formatMoney(goal.target) }}
            </span>
            <span class="block text-[15px] text-muted tabular-nums">{{ goalNote(goal, today) }}</span>
        </Link>
    </li>
</template>

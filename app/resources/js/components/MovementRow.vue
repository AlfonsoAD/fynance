<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import { shortDate } from '@/lib/dates';
import { formatMoney } from '@/lib/money';
import { describe } from '@/lib/movements';
import type { Movement, Workspace } from '@/types';

const props = defineProps<{ movement: Movement; workspace: Workspace; today: string; showDate?: boolean }>();
const info = computed(() => describe(props.movement));
const note = computed(() =>
    [
        props.showDate && shortDate(props.movement.occurred_on, props.today),
        props.movement.concept,
        info.value.detail,
        props.workspace.kind === 'family' && props.movement.author,
        props.movement.memo,
        props.movement.canceled ? 'Anulado' : props.movement.corrected && 'Corregido',
    ]
        .filter(Boolean)
        .join(' · '),
);
const color = computed(() => {
    if (props.movement.canceled) return 'text-muted line-through';
    return { in: 'text-in', out: 'text-out', neutral: '' }[info.value.flow];
});
</script>

<template>
    <li>
        <Link :href="`/w/${workspace.id}/movements/${movement.id}`" class="row group">
            <span class="min-w-0 wrap-anywhere">
                <span
                    class="block font-semibold group-hover:underline"
                    :class="{ 'text-muted line-through': movement.canceled }"
                    >{{ info.title }}</span
                >
                <span class="text-[15px] text-muted">{{ note }}</span>
            </span>
            <span class="amount" :class="color">{{ info.sign }}{{ formatMoney(movement.amount) }}</span>
        </Link>
    </li>
</template>

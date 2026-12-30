<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import TurnRow from '@/components/TurnRow.vue';
import type { ChoreSummary } from '@/types';

const props = defineProps<{ chores: ChoreSummary; base: string; today: string }>();
const page = usePage();
const todo = computed(() => [...props.chores.mine, ...props.chores.open]);
const error = computed(() => (page.props.errors as Record<string, string> | undefined)?.turn);
</script>

<template>
    <section class="mt-8">
        <div class="section-title flex items-baseline justify-between">
            <h2>Quehaceres de hoy</h2>
            <Link :href="`${base}/chores`" class="text-[17px] font-semibold underline underline-offset-4"
                >Ver todo</Link
            >
        </div>
        <p v-if="error" role="alert" class="pt-3 font-semibold text-out">{{ error }}</p>
        <Link v-if="chores.asked" :href="`${base}/chores`" class="row group">
            <span class="font-semibold group-hover:underline"
                >Te piden {{ chores.asked === 1 ? 'un favor' : `${chores.asked} favores` }}</span
            >
            <span class="amount">Responder</span>
        </Link>
        <ul v-if="todo.length">
            <TurnRow
                v-for="t in todo"
                :key="t.id"
                :turn="t"
                :base="base"
                :me="chores.me"
                :today="today"
                can-finish
                from-home
            />
        </ul>
        <p v-else-if="!chores.asked" class="pt-3">Hoy no te toca nada.</p>
    </section>
</template>

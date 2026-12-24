<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3';
import { computed, onBeforeUnmount, onMounted, reactive, watch } from 'vue';
import MovementRow from '@/components/MovementRow.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { longDate, monthLabel } from '@/lib/dates';
import { rememberHistory } from '@/lib/movements';
import type { Account, Movement, Workspace } from '@/types';

interface Filters {
    q: string;
    direction: string;
    month: string;
    account: string;
    page: number;
}

const props = defineProps<{
    workspace: Workspace;
    movements: Movement[];
    hasMore: boolean;
    filters: Filters;
    months: string[];
    accounts: Account[];
    today: string;
}>();

const url = `/w/${props.workspace.id}/history`;
const filters = reactive({
    q: props.filters.q,
    direction: props.filters.direction,
    month: props.filters.month,
    account: props.filters.account,
});
const directions = [
    { value: '', label: 'Todo' },
    { value: 'out', label: 'Gastos' },
    { value: 'in', label: 'Ingresos' },
];
const filtered = computed(() => Object.values(filters).some(Boolean));
const days = computed(() => {
    const groups: { date: string; items: Movement[] }[] = [];
    for (const m of props.movements) {
        const last = groups.at(-1);
        if (last?.date === m.occurred_on) last.items.push(m);
        else groups.push({ date: m.occurred_on, items: [m] });
    }
    return groups;
});

function query(page = 1): Record<string, string> {
    const entries = Object.entries({ ...filters, page: page > 1 ? String(page) : '' });
    return Object.fromEntries(entries.filter(([, value]) => value));
}

let timer: ReturnType<typeof setTimeout> | undefined;
watch(filters, () => {
    clearTimeout(timer);
    timer = setTimeout(
        () =>
            router.get(url, query(), {
                preserveState: true,
                preserveScroll: true,
                replace: true,
                onSuccess: () => rememberHistory(props.workspace.id),
            }),
        250,
    );
});
onMounted(() => rememberHistory(props.workspace.id));
onBeforeUnmount(() => clearTimeout(timer));

const clear = () => Object.assign(filters, { q: '', direction: '', month: '', account: '' });
</script>

<template>
    <AppLayout title="Historial" :workspace="workspace" section="history">
        <div class="grid grid-cols-[minmax(0,1fr)] items-start gap-x-14 md:grid-cols-[minmax(0,1fr)_minmax(0,1.7fr)]">
            <div class="grid gap-4 pt-6 md:sticky md:top-0">
                <TextField v-model="filters.q" label="Buscar" type="search" placeholder="Despensa, Nu, tacos" />
                <div role="group" aria-label="Tipo" class="flex gap-6">
                    <button
                        v-for="d in directions"
                        :key="d.value"
                        type="button"
                        :aria-pressed="filters.direction === d.value"
                        class="min-h-11 border-b-[3px] border-transparent font-semibold aria-pressed:border-ink aria-pressed:font-extrabold"
                        @click="filters.direction = d.value"
                    >
                        {{ d.label }}
                    </button>
                </div>
                <div class="grid grid-cols-2 gap-3 md:grid-cols-1">
                    <label class="grid gap-2 font-extrabold">
                        Mes
                        <select v-model="filters.month" class="field font-normal">
                            <option value="">Todos</option>
                            <option v-for="month in months" :key="month" :value="month">{{ monthLabel(month) }}</option>
                        </select>
                    </label>
                    <label class="grid gap-2 font-extrabold">
                        Cuenta
                        <select v-model="filters.account" class="field font-normal">
                            <option value="">Todas</option>
                            <option v-for="account in accounts" :key="account.id" :value="account.id">
                                {{ account.name }}
                            </option>
                        </select>
                    </label>
                </div>
            </div>
            <div class="pt-2">
                <section v-for="day in days" :key="day.date" class="pt-5">
                    <h2 class="border-b border-ink pb-1 text-[15px] font-semibold text-muted">
                        {{ longDate(day.date, today) }}
                    </h2>
                    <ul>
                        <MovementRow
                            v-for="movement in day.items"
                            :key="movement.id"
                            :movement="movement"
                            :workspace="workspace"
                            :today="today"
                        />
                    </ul>
                </section>
                <div v-if="!movements.length" class="pt-6">
                    <p>{{ filtered ? 'No encontramos movimientos así.' : 'Aún no hay movimientos.' }}</p>
                    <button v-if="filtered" type="button" class="link" @click="clear">Quitar búsqueda y filtros</button>
                    <Link
                        v-else-if="accounts.length"
                        :href="`/w/${workspace.id}/movements/create`"
                        class="btn-primary mt-4"
                        >Registrar gasto</Link
                    >
                </div>
                <nav v-if="hasMore || props.filters.page > 1" aria-label="Páginas" class="flex justify-between pt-3">
                    <Link v-if="props.filters.page > 1" :href="url" :data="query(props.filters.page - 1)" class="link"
                        >Más recientes</Link
                    >
                    <Link v-if="hasMore" :href="url" :data="query(props.filters.page + 1)" class="link ml-auto"
                        >Más antiguos</Link
                    >
                </nav>
            </div>
        </div>
    </AppLayout>
</template>

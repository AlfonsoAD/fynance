<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { computed, reactive, ref } from 'vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { monthLabel } from '@/lib/dates';
import { formatMoney, parseMoney } from '@/lib/money';
import type { Workspace } from '@/types';

interface Line {
    id: string;
    name: string;
    limit: string | null;
    previous: string | null;
    spent: string;
    percent: number;
    remaining: string | null;
}

const props = defineProps<{
    workspace: Workspace;
    budget: {
        month: string;
        lines: Line[];
        planned: boolean;
        limit: string;
        spent: string;
        remaining: string;
        unplanned: string;
    };
    canEdit: boolean;
    previousMonth: string;
    nextMonth: string | null;
}>();

const base = computed(() => `/w/${props.workspace.id}`);
const month = computed(() => monthLabel(props.budget.month));
const monthName = (value: string) => monthLabel(value).split(' ')[0];
const over = (amount: string) => amount.startsWith('-');
const total = computed(() => formatMoney(props.budget.remaining.replace('-', '')).split('.'));
const planned = computed(() => props.budget.lines.filter((l) => l.limit !== null));
const unplanned = computed(() => props.budget.lines.filter((l) => l.limit === null && !/^0+\.0+$/.test(l.spent)));
const canCopy = computed(() => props.budget.lines.some((l) => l.previous !== null));

const editing = ref(false);
const limits = reactive<Record<string, string>>({});
const invalid = reactive<Record<string, boolean>>({});
const form = useForm<{ month: string; items: { id: string; limit: string }[] }>({ month: '', items: [] });
const error = computed(() => Object.values(form.errors)[0]);

function edit(source: 'limit' | 'previous') {
    for (const line of props.budget.lines) {
        const value = line[source];
        limits[line.id] = value === null ? '' : formatMoney(value).slice(1).replace(/\.00$/, '');
        invalid[line.id] = false;
    }
    form.clearErrors();
    editing.value = true;
}

function save() {
    const items: { id: string; limit: string }[] = [];
    let valid = true;
    for (const line of props.budget.lines) {
        const text = (limits[line.id] ?? '').trim();
        const limit = text ? parseMoney(text) : null;
        invalid[line.id] = text !== '' && (limit === null || limit.startsWith('-'));
        if (invalid[line.id]) valid = false;
        else if (limit !== null) items.push({ id: line.id, limit });
    }
    if (!valid) return;
    form.month = props.budget.month;
    form.items = items;
    form.put(`${base.value}/budget`, { onSuccess: () => (editing.value = false) });
}
</script>

<template>
    <AppLayout title="Presupuesto" :workspace="workspace" section="home" :back="base" :focused="editing">
        <template #hero>
            <nav aria-label="Mes" class="mt-1 flex flex-wrap items-center gap-x-6 font-semibold">
                <Link :href="`${base}/budget?month=${previousMonth}`" class="link">{{ monthName(previousMonth) }}</Link>
                <span aria-current="true" class="font-extrabold">{{ month }}</span>
                <Link v-if="nextMonth" :href="`${base}/budget?month=${nextMonth}`" class="link">{{
                    monthName(nextMonth)
                }}</Link>
            </nav>
            <div v-if="budget.planned" class="mt-4">
                <p class="font-semibold">{{ over(budget.remaining) ? 'Superaste el presupuesto por' : 'Te quedan' }}</p>
                <p
                    class="text-[clamp(44px,14vw,68px)] leading-[1.05] font-extrabold tracking-[-0.03em] tabular-nums md:text-[clamp(64px,8vw,92px)]"
                >
                    {{ total[0] }}<small class="text-[0.5em] tracking-normal">.{{ total[1] }}</small>
                </p>
                <p class="mt-2 font-semibold tabular-nums">
                    Gastaste {{ formatMoney(budget.spent) }} de {{ formatMoney(budget.limit) }}
                </p>
            </div>
            <p v-else class="mt-4 text-[24px] leading-tight font-extrabold">Aún no hay presupuesto para este mes</p>
        </template>

        <form v-if="editing" class="max-w-[640px] pt-6 max-md:pb-10" @submit.prevent="save">
            <p>Escribe cuánto quieres gastar como máximo. Deja vacío lo que no quieras limitar.</p>
            <ul class="mt-4">
                <li v-for="line in budget.lines" :key="line.id" class="border-b border-line py-3">
                    <div class="flex items-center justify-between gap-4">
                        <label :for="`limit-${line.id}`" class="font-semibold">{{ line.name }}</label>
                        <input
                            :id="`limit-${line.id}`"
                            v-model="limits[line.id]"
                            class="field w-36 text-right tabular-nums"
                            inputmode="decimal"
                            autocomplete="off"
                            placeholder="Sin límite"
                            :aria-invalid="invalid[line.id]"
                            @input="invalid[line.id] = false"
                            :aria-describedby="invalid[line.id] ? `error-${line.id}` : undefined"
                        />
                    </div>
                    <p
                        v-if="invalid[line.id]"
                        :id="`error-${line.id}`"
                        role="alert"
                        class="mt-1 text-right font-semibold text-out"
                    >
                        Revisa el monto. Por ejemplo: 1,500
                    </p>
                </li>
            </ul>
            <div
                class="fixed inset-x-0 bottom-0 z-10 bg-white px-5 pt-3 pb-[max(14px,env(safe-area-inset-bottom))] md:static md:px-0 md:pt-6"
            >
                <p v-if="error" role="alert" class="mb-2.5 font-semibold text-out">{{ error }}</p>
                <button class="btn-primary" :disabled="form.processing">
                    {{ form.processing ? 'Guardando…' : 'Guardar presupuesto' }}
                </button>
                <button type="button" class="link w-full justify-center" @click="editing = false">Cancelar</button>
            </div>
        </form>

        <div v-else class="columns">
            <section class="pt-6">
                <ul v-if="budget.planned">
                    <li v-for="line in planned" :key="line.id" class="border-b border-line py-3.5">
                        <div class="flex items-baseline justify-between gap-4">
                            <span class="font-semibold">{{ line.name }}</span>
                            <span class="text-right font-semibold tabular-nums">{{
                                over(line.remaining!)
                                    ? `Superado por ${formatMoney(line.remaining!.slice(1))}`
                                    : `Quedan ${formatMoney(line.remaining!)}`
                            }}</span>
                        </div>
                        <div class="mt-2 h-2.5 bg-wash" aria-hidden="true">
                            <div
                                class="h-full"
                                :class="over(line.remaining!) ? 'bg-ink' : 'bg-space'"
                                :style="{ width: `${over(line.remaining!) ? 100 : line.percent}%` }"
                            />
                        </div>
                        <p class="mt-1.5 text-[15px] text-muted tabular-nums">
                            {{ formatMoney(line.spent) }} de {{ formatMoney(line.limit!) }}
                        </p>
                    </li>
                </ul>
                <template v-if="canEdit">
                    <button type="button" :class="budget.planned ? 'link mt-3' : 'btn-primary'" @click="edit('limit')">
                        {{ budget.planned ? 'Cambiar presupuesto' : 'Hacer presupuesto' }}
                    </button>
                    <button
                        v-if="!budget.planned && canCopy"
                        type="button"
                        class="link mt-1.5"
                        @click="edit('previous')"
                    >
                        Empezar con el de {{ monthLabel(previousMonth).toLowerCase() }}
                    </button>
                </template>
                <p v-else-if="!budget.planned">
                    {{ workspace.role === 'member' ? 'Quien administra el hogar puede hacerlo.' : 'Este mes ya pasó.' }}
                </p>
            </section>
            <section v-if="unplanned.length" class="pt-9 md:pt-6">
                <h2 class="section-title">Sin presupuesto</h2>
                <ul>
                    <li v-for="line in unplanned" :key="line.id" class="row">
                        <span class="font-semibold">{{ line.name }}</span>
                        <span class="amount">{{ formatMoney(line.spent) }}</span>
                    </li>
                </ul>
            </section>
        </div>
    </AppLayout>
</template>

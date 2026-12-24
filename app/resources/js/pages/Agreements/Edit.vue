<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import { computed, reactive, ref } from 'vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import SaveBar from '@/components/SaveBar.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { frequencies } from '@/lib/contributions';
import { parseMoney } from '@/lib/money';
import { editableAmount } from '@/lib/moneyForm';
import type { ContributionPlan, Member, Workspace } from '@/types';

const props = defineProps<{ workspace: Workspace; members: Member[]; plan: ContributionPlan | null; today: string }>();

const base = `/w/${props.workspace.id}`;
const methods = [
    { value: 'equal', label: 'Todos lo mismo' },
    { value: 'fixed', label: 'Cada quien distinto' },
    { value: 'weighted', label: 'Por partes de un total' },
];
const shareOf = (member: Member) => props.plan?.shares.find((s) => s.member_id === member.id);
const amounts = reactive<Record<string, string>>({});
const weights = reactive<Record<string, string>>({});
for (const m of props.members) {
    amounts[m.id] = editableAmount(shareOf(m)?.amount);
    weights[m.id] = String(shareOf(m)?.weight ?? (props.plan ? '' : 1));
}
const same = ref(editableAmount(props.plan?.method === 'equal' ? props.plan.shares[0]?.amount : null));
const total = ref(editableAmount(props.plan?.total_target));
const form = useForm<{
    method: string;
    frequency: string;
    starts_on: string;
    total: string;
    shares: { member: string; amount: string; weight: number }[];
}>({
    method: props.plan?.method ?? 'equal',
    frequency: props.plan?.frequency ?? 'weekly',
    starts_on: props.today,
    total: '0',
    shares: [],
});
const problem = ref('');
const dialog = ref<InstanceType<typeof ConfirmDialog>>();
const sharesError = computed(() => problem.value || form.errors.shares || form.errors.total);
const startHint = computed(() =>
    form.frequency === 'semimonthly'
        ? 'Las cuotas caen el 15 y el último día del mes, desde esta fecha.'
        : 'Las siguientes cuotas se cuentan desde esta fecha.',
);

function save() {
    problem.value = '';
    const positive = (text: string) => {
        const value = parseMoney(text);
        return value && !value.startsWith('-') && !/^0+\.0+$/.test(value) ? value : null;
    };
    const shares: typeof form.shares = [];
    for (const m of props.members) {
        const share = { member: m.id, amount: '0', weight: 0 };
        if (form.method === 'weighted') {
            const text = weights[m.id]!.trim();
            if (!text || text === '0') continue;
            if (!/^\d{1,4}$/.test(text) || Number(text) > 1000) {
                problem.value = `Revisa las partes de ${m.name}: usa un número entero.`;
                return;
            }
            share.weight = Number(text);
        } else {
            const text = form.method === 'equal' ? same.value : amounts[m.id]!;
            if (form.method === 'fixed' && /^0*$/.test(text.trim())) continue;
            const value = positive(text);
            if (!value) {
                problem.value = 'Revisa los montos. Por ejemplo: 800 o 1,250.50';
                return;
            }
            share.amount = value;
        }
        shares.push(share);
    }
    const target = form.method === 'weighted' ? positive(total.value) : '0';
    if (!target || !shares.length) {
        problem.value = 'Escribe cuánto juntan y cuánto pone cada quien.';
        return;
    }
    form.total = target;
    form.shares = shares;
    form.put(`${base}/agreement`);
}
</script>

<template>
    <AppLayout title="Acuerdo del hogar" :workspace="workspace" section="home" :back="`${base}/contributions`" focused>
        <form class="columns" @input="problem = ''" @submit.prevent="save">
            <div class="grid gap-6 pt-6">
                <ChoiceGroup v-model="form.method" label="¿Cómo se reparten?" :options="methods" />
                <TextField
                    v-if="form.method === 'equal'"
                    v-model="same"
                    label="¿Cuánto pone cada quien?"
                    inputmode="decimal"
                    autocomplete="off"
                    placeholder="0.00"
                />
                <template v-else>
                    <TextField
                        v-if="form.method === 'weighted'"
                        v-model="total"
                        label="¿Cuánto juntan entre todos?"
                        inputmode="decimal"
                        autocomplete="off"
                        placeholder="0.00"
                    />
                    <fieldset>
                        <legend class="font-extrabold">
                            {{
                                form.method === 'weighted'
                                    ? '¿Cuántas partes le tocan a cada quien?'
                                    : '¿Cuánto pone cada quien?'
                            }}
                        </legend>
                        <p class="mt-1 text-[15px] text-muted">
                            {{
                                form.method === 'weighted'
                                    ? 'Por ejemplo, 2 y 1: una persona pone el doble que la otra. Deja vacío a quien no aporta.'
                                    : 'Deja vacío a quien no aporta.'
                            }}
                        </p>
                        <div
                            v-for="m in members"
                            :key="m.id"
                            class="flex items-center justify-between gap-4 border-b border-line py-2.5"
                        >
                            <label :for="`share-${m.id}`" class="font-semibold">{{ m.name }}</label>
                            <input
                                v-if="form.method === 'weighted'"
                                :id="`share-${m.id}`"
                                v-model="weights[m.id]"
                                class="field w-36 text-right"
                                inputmode="numeric"
                                autocomplete="off"
                            />
                            <input
                                v-else
                                :id="`share-${m.id}`"
                                v-model="amounts[m.id]"
                                class="field w-36 text-right tabular-nums"
                                inputmode="decimal"
                                autocomplete="off"
                                placeholder="0.00"
                            />
                        </div>
                    </fieldset>
                </template>
            </div>
            <div class="mt-6 grid content-start gap-6 max-md:pb-6">
                <ChoiceGroup v-model="form.frequency" label="¿Cada cuándo?" :options="frequencies" />
                <TextField
                    v-model="form.starts_on"
                    label="Desde"
                    type="date"
                    :min="today"
                    required
                    :hint="startHint"
                    :error="form.errors.starts_on"
                />
                <p v-if="plan">Las cuotas anteriores a esa fecha no cambian.</p>
                <button v-if="plan" type="button" class="link justify-self-start text-out" @click="dialog?.open()">
                    Terminar el acuerdo
                </button>
                <SaveBar label="Guardar acuerdo" :processing="form.processing" :error="sharesError" />
            </div>
        </form>
        <ConfirmDialog
            ref="dialog"
            title="¿Terminar el acuerdo?"
            action="Sí, terminar"
            @confirm="router.delete(`${base}/agreement`)"
        >
            Ya no se generarán cuotas. Lo que quedó pendiente antes de hoy se conserva.
        </ConfirmDialog>
    </AppLayout>
</template>

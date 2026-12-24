<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import AmountField from '@/components/AmountField.vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import SaveBar from '@/components/SaveBar.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { compareMoney, formatMoney, parseMoney } from '@/lib/money';
import { editableAmount, useMoneyForm } from '@/lib/moneyForm';
import type { Goal, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    goal: Goal;
    kind: 'reserve' | 'release';
    sources: { id: string; name: string; household: boolean; free: string; held: string }[];
    personalId: string;
    requestKey: string;
}>();

const url = `/w/${props.workspace.id}/goals/${props.goal.id}`;
const releasing = props.kind === 'release';
const limit = (s: (typeof props.sources)[number]) => (releasing ? s.held : s.free);
const usable = props.sources.filter((s) => compareMoney(limit(s), '0.00') > 0);
const choices = usable.map((s) => ({
    value: s.id,
    label: `${s.name}${s.household ? ' (hogar)' : ''}: ${formatMoney(limit(s))}`,
}));
const form = useForm({ key: props.requestKey, kind: props.kind, amount: '', account: usable[0]?.id ?? '' });
const suggested =
    !releasing && props.goal.pace && usable[0] && compareMoney(usable[0].free, props.goal.pace.amount) >= 0
        ? props.goal.pace.amount
        : null;
const { amount, failure, send } = useMoneyForm(form, editableAmount(suggested));
const amountField = ref<InstanceType<typeof AmountField>>();
const summary = computed(() => {
    const value = parseMoney(amount.value);
    const source = usable.find((s) => s.id === form.account);
    if (!value || !source) return '';
    if (releasing) return `${formatMoney(value)} vuelven a estar libres en ${source.name}.`;
    const privacy = props.workspace.kind === 'family' && !source.household ? ' Tu familia no ve de qué cuenta.' : '';
    return `${formatMoney(value)} siguen en ${source.name}, apartados para ${props.goal.name}.${privacy}`;
});

function submit() {
    if (!send('post', `${url}/reservations`)) amountField.value?.focus();
}
</script>

<template>
    <AppLayout
        :title="releasing ? 'Sacar de la meta' : 'Apartar dinero'"
        :workspace="workspace"
        section="home"
        :back="url"
        focused
    >
        <template v-if="usable.length" #hero>
            <AmountField
                ref="amountField"
                v-model="amount"
                form="reservation"
                :label="releasing ? '¿Cuánto quieres sacar?' : `¿Cuánto apartas para ${goal.name}?`"
                :error="form.errors.amount"
            />
        </template>
        <div v-if="!usable.length" class="max-w-[560px] pt-6">
            <p>{{ releasing ? 'No tienes dinero apartado en esta meta.' : 'No tienes dinero libre para apartar.' }}</p>
            <Link :href="releasing ? url : `/w/${personalId}/accounts`" class="btn-primary mt-5">{{
                releasing ? 'Ver la meta' : 'Ver tus cuentas'
            }}</Link>
        </div>
        <form v-else id="reservation" class="max-w-[640px] pt-6" @submit.prevent="submit">
            <ChoiceGroup
                v-model="form.account"
                :label="releasing ? '¿De qué cuenta?' : '¿En qué cuenta está?'"
                :options="choices"
                :error="form.errors.account"
            />
            <p class="mt-5" aria-live="polite">{{ summary }}</p>
            <SaveBar :label="releasing ? 'Sacar' : 'Apartar'" :processing="form.processing" :error="failure" />
        </form>
    </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import MoneyInput from '@/components/MoneyInput.vue';
import { addZeros, formatMoney, parseMoney, plainMoney, sumMoney } from '@/lib/money';

defineProps<{ label: string; form: string; error?: string; currency?: string }>();
const model = defineModel<string>({ required: true });
const input = ref<InstanceType<typeof MoneyInput>>();
const typed = ref(model.value);
const added = ref<string[]>([]);
const total = computed(() =>
    added.value.length ? plainMoney(sumMoney([...added.value, parseMoney(typed.value) ?? '0.00'])) : typed.value,
);
const settled = ref({ amount: '', sum: '' });
const sum = computed(() => {
    if (!added.value.length) return settled.value.amount === typed.value ? settled.value.sum : '';
    const last = parseMoney(typed.value);
    return `${[...added.value, ...(last ? [last] : [])].map(formatMoney).join(' + ')} = $${total.value}`;
});

watch(total, (value) => (model.value = value), { flush: 'sync' });
watch(model, (value) => {
    if (value === total.value) return;
    added.value = [];
    typed.value = value;
});

function add() {
    const amount = parseMoney(typed.value);
    if (amount && /[1-9]/.test(amount)) {
        added.value.push(amount);
        typed.value = '';
    }
    input.value?.focus();
}

function addWithKey(event: KeyboardEvent) {
    if (event.key !== '+') return;
    event.preventDefault();
    add();
}

// The sum stays in view: hiding it would move what is being tapped.
function finish() {
    if (!added.value.length) return;
    const value = total.value;
    settled.value = { amount: value, sum: sum.value };
    added.value = [];
    typed.value = value;
}

function zeros() {
    typed.value = addZeros(typed.value);
    input.value?.focus();
}

defineExpose({ focus: () => input.value?.focus() });
onMounted(() => {
    input.value?.focus();
    input.value?.select();
});
</script>

<template>
    <div class="mt-4 max-w-[560px]">
        <label for="amount" class="font-semibold">{{ label }}</label>
        <div
            class="mt-1 flex items-baseline gap-2 border-b-[3px] border-ink focus-within:shadow-[0_3px_0_var(--color-ink)]"
        >
            <span aria-hidden="true" class="text-[34px] font-extrabold md:text-[44px]">$</span>
            <MoneyInput
                id="amount"
                ref="input"
                v-model="typed"
                :form="form"
                placeholder="0.00"
                :aria-invalid="!!error"
                aria-describedby="amount-error amount-sum"
                class="w-full min-w-0 flex-1 bg-transparent py-1 text-[clamp(40px,14vw,56px)] leading-[1.1] font-extrabold tracking-[-0.03em] outline-0 placeholder:text-ink/40 md:text-[72px]"
                @keydown="addWithKey"
                @blur="finish"
            />
            <small>{{ currency ?? 'MXN' }}</small>
        </div>
        <!-- Keeps the focus, and with it the phone's keyboard, in the amount. -->
        <div class="mt-3 flex gap-2" @mousedown.prevent>
            <button type="button" class="btn-key" aria-label="Agregar dos ceros" @click="zeros">00</button>
            <button type="button" class="btn-key" @click="add">+ Sumar otro</button>
        </div>
        <p id="amount-sum" role="status" class="font-semibold wrap-anywhere tabular-nums" :class="{ 'mt-2': sum }">
            {{ sum }}
        </p>
        <p id="amount-error" role="alert" class="mt-2 font-extrabold empty:hidden">{{ error }}</p>
    </div>
</template>

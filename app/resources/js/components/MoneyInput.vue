<script setup lang="ts">
import { ref } from 'vue';
import { parseMoney, plainMoney, typedMoney } from '@/lib/money';

const model = defineModel<string>({ required: true });
const input = ref<HTMLInputElement>();

// Pasted, dictated or autofilled amounts arrive whole; only keystrokes fill in from the cents.
const isWhole = ({ inputType, data }: InputEvent) =>
    !inputType ||
    ['insertFromPaste', 'insertFromDrop', 'insertReplacementText'].includes(inputType) ||
    (inputType === 'insertText' && (data?.length ?? 0) > 1);

function read(event: InputEvent, text: string): string | null {
    if (isWhole(event)) {
        const amount = parseMoney(text);
        return amount && plainMoney(amount);
    }
    const typed = typedMoney(text);
    return event.inputType.startsWith('delete') && typed && !/[1-9]/.test(typed) ? '' : typed;
}

function update(event: Event) {
    const element = event.target as HTMLInputElement;
    model.value = element.value = read(event as InputEvent, element.value) ?? model.value;
    toEnd();
}

function toEnd() {
    const element = input.value;
    if (element && element.selectionStart === element.selectionEnd)
        element.setSelectionRange(element.value.length, element.value.length);
}

defineExpose({ focus: () => input.value?.focus(), select: () => input.value?.select() });
</script>

<template>
    <input ref="input" :value="model" inputmode="numeric" autocomplete="off" @input="update" @click="toEnd" />
</template>

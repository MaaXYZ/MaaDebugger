<template>
    <UTooltip :text="t('controller.scaling.title')">
        <UButton icon="i-lucide-settings" variant="outline" :color="custom ? 'primary' : 'neutral'"
            :aria-label="t('controller.scaling.title')" :disabled="store.connecting" @click="show" />
    </UTooltip>
    <UModal v-model:open="open" :title="t('controller.scaling.title')" :description="t('controller.scaling.description')"
        :ui="{ content: 'sm:max-w-md' }">
        <template #body>
            <form class="space-y-4" @submit.prevent="save">
                <UFormField :label="t('controller.scaling.mode')">
                    <USelect v-model="mode" :items="items" class="w-full" />
                </UFormField>
                <div v-if="mode === 'expand'" class="grid grid-cols-2 gap-3">
                    <UFormField :label="t('controller.scaling.width')">
                        <UInput v-model.number="width" type="number" min="1" :max="maxDimension" step="1" required class="w-full" />
                    </UFormField>
                    <UFormField :label="t('controller.scaling.height')">
                        <UInput v-model.number="height" type="number" min="1" :max="maxDimension" step="1" required class="w-full" />
                    </UFormField>
                    <p class="col-span-2 text-sm text-muted">{{ t('controller.scaling.hint') }}</p>
                </div>
                <UFormField v-else-if="mode === 'short'" :label="t('controller.scaling.shortLength')">
                    <UInput v-model.number="short" type="number" min="1" :max="maxDimension" step="1" required class="w-full" />
                </UFormField>
                <UFormField v-else-if="mode === 'long'" :label="t('controller.scaling.longLength')">
                    <UInput v-model.number="long" type="number" min="1" :max="maxDimension" step="1" required class="w-full" />
                </UFormField>
                <p v-if="!valid" class="text-sm text-error">{{ t('controller.scaling.invalid', { max: maxDimension }) }}</p>
                <div class="flex justify-end gap-2">
                    <UButton color="neutral" variant="outline" :label="t('common.cancel')" @click="() => { open = false }" />
                    <UButton type="submit" :label="t('common.save')" :disabled="!valid" />
                </div>
            </form>
        </template>
    </UModal>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useControllerStore } from '@/stores/controller'

const { t } = useI18n()
const store = useControllerStore()
const modes = ['short', 'long', 'expand', 'raw'] as const
const items = computed(() => modes.map(value => ({ value, label: t(`controller.scaling.${value}`) })))
const open = ref(false)
const mode = ref<typeof modes[number]>('short')
const short = ref(720)
const long = ref(1280)
const width = ref(1280)
const height = ref(720)
const custom = computed(() => Boolean(store.display.display_expand || store.display.display_raw ||
    store.display.display_long_side || (store.display.display_short_side ?? 720) !== 720))

function show() {
    const options = store.display
    mode.value = options.display_raw ? 'raw' : options.display_expand ? 'expand' : options.display_long_side ? 'long' : 'short'
    short.value = options.display_short_side ?? 720
    long.value = options.display_long_side ?? 1280
    width.value = options.display_expand?.[0] ?? 1280
    height.value = options.display_expand?.[1] ?? 720
    open.value = true
}

const maxDimension = 8192
function validSize(value: number) {
    return Number.isInteger(value) && value > 0 && value <= maxDimension
}

const valid = computed(() => {
    switch (mode.value) {
        case 'short': return validSize(short.value)
        case 'long': return validSize(long.value)
        case 'expand': return validSize(width.value) && validSize(height.value)
        default: return mode.value === 'raw'
    }
})

function save() {
    if (!valid.value) return
    switch (mode.value) {
        case 'short': store.display = { display_short_side: short.value }; break
        case 'long': store.display = { display_long_side: long.value }; break
        case 'expand': store.display = { display_expand: [width.value, height.value] }; break
        case 'raw': store.display = { display_raw: true }; break
    }
    open.value = false
}
</script>

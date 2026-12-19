<template>
    <div class="flex flex-col gap-3 h-full">
        <!-- Action Buttons Row -->
        <div class="flex flex-row gap-2">
            <UTooltip :text="t('common.detect')">
                <UButton color="success" variant="outline" icon="i-lucide-search" size="xl" :loading="detecting"
                    @click="onDetect" />
            </UTooltip>

            <UTooltip :text="t('common.connect')">
                <UButton color="primary" variant="outline" icon="i-lucide-link" size="xl" :loading="connecting"
                    :disabled="!selectedDevice || connecting" @click="onConnect" />
            </UTooltip>

            <UTooltip :text="t('common.disconnect')">
                <UButton color="error" variant="outline" icon="i-lucide-unlink" size="xl" @click="onDisconnect" />
            </UTooltip>
        </div>

        <!-- Device Select -->
        <div class="flex flex-1 items-center gap-2">
            <USelectMenu v-model="selectedDevice" value-key="value" :items="deviceItems"
                :placeholder="t('adb.selectDevice')" class="w-full" size="xl" />
        </div>

        <!-- ADB Configuration (inline, no modal) -->
        <UFormField name="adb_path" :label="t('adb.path')">
            <UInput v-model="config.adb_path" :placeholder="t('adb.pathPlaceholder')" icon="i-lucide-folder" class="w-full" />
        </UFormField>

        <UFormField name="adb_address" :label="t('adb.address')">
            <UInput v-model="config.adb_address" :placeholder="t('adb.addressPlaceholder')" icon="i-lucide-network" class="w-full" />
        </UFormField>

        <UFormField name="screencap" :label="t('adb.screencapMethod')">
            <div class="flex gap-2">
                <USelect v-model="config.screencap_method" :items="screencapMethods" class="min-w-0 flex-1" arrow />
                <DisplaySettings />
            </div>
        </UFormField>

        <UFormField name="input" :label="t('adb.inputMethod')">
            <USelect v-model="config.input_method" :items="inputMethods" class="w-full" arrow />
        </UFormField>

        <UFormField name="extra" :label="t('adb.extraConfig')">
            <UButton color="neutral" variant="outline" icon="i-lucide-file-json" :label="t('adb.editJson')" class="w-full"
                @click="onEditExtra" />
        </UFormField>

        <component :is="jsonEditorModalComponent" v-if="jsonEditorModalComponent" v-model:open="extraEditorOpen"
            v-model="controllerStore.adbConfig" :title="t('adb.extraConfigTitle')" :description="t('adb.extraConfigDescription')" />
    </div>
</template>

<script setup lang="ts">
import DisplaySettings from './DisplaySettings.vue'
import { ref, reactive, watch, computed, onMounted, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import { detectAdbDevices, connectController, disconnectController, getControllerMethod } from '@/api/http'
import type { AdbDeviceInfo, ConnectControllerRequest, MethodItems } from '@/types/api'
import { useControllerStore, DEFAULT_ADB_SCREENCAP, DEFAULT_ADB_INPUT } from '@/stores/controller'

const emit = defineEmits<{
    (e: 'connected'): void
}>()

const toast = useToast()
const { t } = useI18n()

// --- Device Select ---
interface DeviceItem {
    label: string
    value: string
}

const deviceItems = ref<DeviceItem[]>([])
const deviceMap = ref<Record<string, AdbDeviceInfo>>({})
const controllerStore = useControllerStore()

const selectedDevice = ref<string>(controllerStore.selectedAdbDevice)
const detecting = ref(false)
// connecting 使用 store 中的全局状态，以便 TaskCard 等组件检查
const connecting = computed({
    get: () => controllerStore.connecting,
    set: (v: boolean) => { controllerStore.connecting = v },
})

watch(selectedDevice, (value) => {
    controllerStore.selectedAdbDevice = value
    ensureSelectedItemVisible(value)
})

/**
 * 确保当前选中值即使未检测到设备，也能在下拉列表里可见
 */
function ensureSelectedItemVisible(value: string) {
    if (!value) return
    if (deviceItems.value.some(item => item.value === value)) return
    deviceItems.value = [{ label: value, value }, ...deviceItems.value]
}

// 初始恢复持久化选中值时，先放入下拉选项，避免出现"已选中但列表 No data"
ensureSelectedItemVisible(selectedDevice.value)

/**
 * 从后端检测 ADB 设备
 */
async function onDetect() {
    detecting.value = true
    try {
        const devices = await detectAdbDevices()
        // Filter out devices with empty address since SelectItem does not allow empty value
        const validDevices = devices.filter(d => d.address)

        const newItems = validDevices.map(d => ({
            label: `${d.name} (${d.address})`,
            value: `${d.name} (${d.address})`,
        }))

        deviceMap.value = Object.fromEntries(validDevices.map(d => [`${d.name} (${d.address})`, d]))
        deviceItems.value = newItems

        // Warn user when no devices are found
        if (deviceItems.value.length === 0) {
            toast.add({
                id: 'ctrl-toast',
                title: t('adb.noDevicesFound'),
                description: t('adb.noDevicesDescription'),
                icon: 'i-lucide-triangle-alert',
                color: 'warning',
            })
            selectedDevice.value = ''
            controllerStore.selectedAdbDevice = ''
        } else if (deviceMap.value[controllerStore.selectedAdbDevice]) {
            selectedDevice.value = controllerStore.selectedAdbDevice
        } else {
            const matched = validDevices.find((d) => {
                if (!controllerStore.adbAddress) return false
                return d.address === controllerStore.adbAddress
                    && (!controllerStore.adbPath || d.adb_path === controllerStore.adbPath)
            })

            if (matched) {
                const label = `${matched.name} (${matched.address})`
                selectedDevice.value = label
                controllerStore.selectedAdbDevice = label
            } else if (deviceMap.value[selectedDevice.value]) {
                // 保留当前选中
            } else {
                selectedDevice.value = deviceItems.value[0]!.value
                controllerStore.selectedAdbDevice = selectedDevice.value
            }
        }
    } catch (err) {
        console.error('[ADB] Detect failed:', err)
    } finally {
        detecting.value = false
        ensureSelectedItemVisible(selectedDevice.value)
    }
}

// --- 连接核心逻辑 ---

/**
 * 内部统一连接函数
 */
async function doConnect(params: ConnectControllerRequest): Promise<boolean> {
    if (!params.adb_address) {
        console.error('[ADB] Connect failed: adb_address is empty')
        return false
    }

    connecting.value = true
    try {
        const result = await connectController({ ...params, ...controllerStore.display })
        if (!result.succeed) {
            console.error('[ADB] Connect failed:', result.msg)
            toast.add({
                id: 'ctrl-toast',
                title: t('common.controllerConnectFailed'),
                description: result.msg || t('common.unknownErrorMsg'),
                icon: 'i-lucide-circle-x',
                color: 'error',
            })
            return false
        }

        toast.add({
            id: 'ctrl-toast',
            title: t('common.controllerConnected'),
            icon: 'i-lucide-check-circle',
            color: 'success',
        })

        emit('connected')

        // 连接成功 → 持久化
        controllerStore.selectedAdbDevice = selectedDevice.value
        controllerStore.updateAdbConfig({
            adb_path: params.adb_path ?? '',
            adb_address: params.adb_address ?? '',
            screencap_method: params.adb_screencap_method ?? DEFAULT_ADB_SCREENCAP,
            input_method: params.adb_input_method ?? DEFAULT_ADB_INPUT,
            adb_config: params.adb_config,
        })
        return true
    } catch (err) {
        console.error('[ADB] Connect failed:', err)
        return false
    } finally {
        connecting.value = false
    }
}

/**
 * 连接选中的 ADB 设备（工具栏按钮）
 */
async function onConnect() {
    if (!selectedDevice.value) return

    const device = deviceMap.value[selectedDevice.value]

    // 回退链：config（编辑值）→ device（已检测）→ store（持久化）
    await doConnect({
        type: 'adb',
        adb_path: config.adb_path || device?.adb_path || controllerStore.adbPath,
        adb_address: config.adb_address || device?.address || controllerStore.adbAddress,
        adb_screencap_method: config.screencap_method || device?.screencap_methods || controllerStore.screencapMethod,
        adb_input_method: config.input_method || device?.input_methods || controllerStore.inputMethod,
        adb_config: device?.config || controllerStore.adbConfig || '',
    })
}

/**
 * 断开 Controller
 */
async function onDisconnect() {
    try {
        const result = await disconnectController()
        if (result && !result.succeed) {
            toast.add({
                id: 'ctrl-toast',
                title: t('common.controllerDisconnectFailed'),
                description: result.msg,
                icon: 'i-lucide-circle-x',
                color: 'error',
            })
        } else {
            toast.add({
                id: 'ctrl-toast',
                title: t('common.controllerDisconnected'),
                icon: 'i-lucide-unlink',
                color: 'warning',
            })
        }
    } catch (err) {
        console.error('[ADB] Disconnect failed:', err)
    }
}

// --- ADB Configuration (inline) ---
const screencapMethods = ref<MethodItems[]>([])
const inputMethods = ref<MethodItems[]>([])

onMounted(async () => {
    try {
        const [screencapResp, inputResp] = await Promise.all([
            getControllerMethod('adb_screencap'),
            getControllerMethod('adb_input'),
        ])
        screencapMethods.value = screencapResp.data ?? []
        inputMethods.value = inputResp.data ?? []
    } catch (err) {
        console.error('[ADB] Load controller methods failed:', err)
        screencapMethods.value = []
        inputMethods.value = []
    }
})

// 编辑状态
const config = reactive({
    adb_path: '',
    adb_address: '',
    screencap_method: DEFAULT_ADB_SCREENCAP,
    input_method: DEFAULT_ADB_INPUT,
})

// 持久化异步恢复后，同步到本地 UI 状态
watch(
    () => [
        controllerStore.adbPath,
        controllerStore.adbAddress,
        controllerStore.screencapMethod,
        controllerStore.inputMethod,
    ],
    ([adbPath, adbAddress, screencapMethod, inputMethod]) => {
        config.adb_path = adbPath ?? ''
        config.adb_address = adbAddress ?? ''
        config.screencap_method = screencapMethod ?? DEFAULT_ADB_SCREENCAP
        config.input_method = inputMethod ?? DEFAULT_ADB_INPUT
    },
    { immediate: true },
)

watch(
    () => controllerStore.selectedAdbDevice,
    (value) => {
        if (value !== selectedDevice.value) {
            selectedDevice.value = value
        }
    },
    { immediate: true },
)

// 选中设备变化时，自动填充检测到的设备信息到 config
watch(selectedDevice, (value) => {
    const device = value ? deviceMap.value[value] : null
    if (device) {
        config.adb_path = device.adb_path
        config.adb_address = device.address
        config.screencap_method = device.screencap_methods
        config.input_method = device.input_methods
    }
})

// config 变化时自动保存到 store
watch(
    () => [config.adb_path, config.adb_address, config.screencap_method, config.input_method] as const,
    ([adbPath, adbAddress, screencapMethod, inputMethod]) => {
        controllerStore.updateAdbConfig({
            adb_path: adbPath,
            adb_address: adbAddress,
            screencap_method: screencapMethod,
            input_method: inputMethod,
        })
    },
)

const extraEditorOpen = ref(false)
const jsonEditorModalComponent = ref<Component | null>(null)

async function ensureJsonEditorLoaded() {
    if (jsonEditorModalComponent.value) return

    const modalModule = await import('@/components/MonacoEditor/JsonEditorModal.vue')
    jsonEditorModalComponent.value = modalModule.default as Component
}

async function onEditExtra() {
    await ensureJsonEditorLoaded()
    extraEditorOpen.value = true
}

// Expose for parent component
defineExpose({
    config,
    selectedDevice,
})
</script>

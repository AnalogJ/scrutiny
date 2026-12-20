import {formatDate} from '@angular/common';
import {AppConfig} from 'app/core/config/app.config';
import {DeviceModel} from 'app/core/models/device-model';
import {DeviceSummaryModel} from 'app/core/models/device-summary-model';
import {DeviceHoursPipe} from 'app/shared/device-hours.pipe';
import {DeviceStatusPipe} from 'app/shared/device-status.pipe';
import {DeviceTitlePipe} from 'app/shared/device-title.pipe';
import {FileSizePipe} from 'app/shared/file-size.pipe';
import {TemperaturePipe} from 'app/shared/temperature.pipe';

export type GridFilterType = 'text' | 'select' | 'number'

export interface GridCell {
    // what is shown, and what text and select filters match on
    text: string;
    // what is sorted on, and what number filters match on unless the column has a filterValue. null when there is no data
    value: string | number | null;
    cssClass?: string;
    tooltip?: string;
}

export interface GridColumn {
    key: string;
    label: string;
    filter: GridFilterType;
    numeric?: boolean;
    placeholder?: (config: AppConfig) => string;
    filterHint?: (config: AppConfig) => string;
    // converts the value of a cell to the number that the filter matches on
    filterValue?: (value: number) => number;
    cell: (summary: DeviceSummaryModel, config: AppConfig) => GridCell;
}

const NO_DATA = '--'
const HOURS_PER_YEAR = 365.25 * 24
const MS_PER_DAY = 24 * 60 * 60 * 1000
const STATUS_ORDER = {failed: 0, unknown: 1, passed: 2}
const STATUS_TEXT = {failed: 'Failed', unknown: 'No Data', passed: 'Passed'}
const STATUS_CLASS = {failed: 'text-red', unknown: 'text-yellow', passed: 'text-green'}

const daysAgo = (timestamp: number) => (Date.now() - timestamp) / MS_PER_DAY

const textCell = (text?: string): GridCell => ({text: text || NO_DATA, value: text || null})

function statusCell({device, smart}: DeviceSummaryModel, config: AppConfig): GridCell {
    const hasData = !!smart?.collector_date
    const threshold = config.metrics.status_threshold
    const status = DeviceStatusPipe.deviceStatusForModelWithThreshold(device, hasData, threshold)
    return {
        text: STATUS_TEXT[status],
        value: STATUS_ORDER[status],
        cssClass: STATUS_CLASS[status],
        tooltip: status === 'failed' ? DeviceStatusPipe.deviceStatusForModelWithThreshold(device, hasData, threshold, true) : ''
    }
}

// The host and the model have their own columns, so they are left out of the default title
function deviceName(device: DeviceModel, config: AppConfig): string {
    const title = config.dashboard_display === 'name'
        ? device.friendly_name
        : DeviceTitlePipe.deviceTitleForType(device, config.dashboard_display)
    if (title) {
        return title
    }
    const showType = device.device_type && device.device_type !== 'scsi' && device.device_type !== 'ata'
    return `/dev/${device.device_name}` + (showType ? ` - ${device.device_type}` : '')
}

function temperatureCell({smart}: DeviceSummaryModel, config: AppConfig): GridCell {
    if (!smart?.collector_date || smart.temp == null) {
        return textCell()
    }
    const value = config.temperature_unit === 'fahrenheit' ? TemperaturePipe.celsiusToFahrenheit(smart.temp) : smart.temp
    return {value, text: `${TemperaturePipe.formatTemperature(value, config.temperature_unit, true)}`}
}

function poweredOnCell({smart}: DeviceSummaryModel, config: AppConfig): GridCell {
    if (!smart?.power_on_hours) {
        return textCell()
    }
    const inHours = config.powered_on_hours_unit === 'device_hours'
    const years = smart.power_on_hours / HOURS_PER_YEAR
    // new devices would show as "0 years"
    const format = years < 0.1 ? {units: ['d'], round: true} : {units: ['y'], maxDecimalPoints: 1}
    return {
        value: inHours ? smart.power_on_hours : years,
        text: DeviceHoursPipe.format(smart.power_on_hours, config.powered_on_hours_unit, format)
    }
}

function updatedCell({smart}: DeviceSummaryModel): GridCell {
    if (!smart?.collector_date) {
        return textCell()
    }
    const timestamp = new Date(smart.collector_date).getTime()
    const days = daysAgo(timestamp)
    return {
        value: timestamp,
        text: formatDate(smart.collector_date, 'yyyy-MM-dd HH:mm', 'en-US'),
        // same limits as the dashboard tiles
        cssClass: days > 30 ? 'text-red' : days > 14 ? 'text-yellow' : ''
    }
}

export const GRID_COLUMNS: GridColumn[] = [
    {key: 'status', label: 'Status', filter: 'select', cell: statusCell},
    {key: 'host', label: 'Host', filter: 'select', cell: ({device}) => textCell(device.host_id)},
    {key: 'device', label: 'Device', filter: 'text', cell: ({device}, config) => textCell(deviceName(device, config))},
    {key: 'model', label: 'Model', filter: 'text', cell: ({device}) => textCell(device.model_name)},
    {key: 'serial', label: 'Serial', filter: 'text', cell: ({device}) => textCell(device.serial_number)},
    {
        key: 'capacity', label: 'Capacity', filter: 'select', numeric: true,
        cell: ({device}, config) => device.capacity
            ? {value: device.capacity, text: new FileSizePipe().transform(device.capacity, config.file_size_si_units)}
            : textCell()
    },
    {key: 'protocol', label: 'Protocol', filter: 'select', cell: ({device}) => textCell(device.device_protocol)},
    {
        key: 'rpm', label: 'RPM', filter: 'select', numeric: true,
        cell: ({device}) => device.rotational_speed
            ? {value: device.rotational_speed, text: `${device.rotational_speed}`}
            : textCell()
    },
    {
        key: 'temp', label: 'Temp', filter: 'number', numeric: true,
        placeholder: () => '>40',
        filterHint: (config) => config.temperature_unit === 'fahrenheit' ? '°F' : '°C',
        cell: temperatureCell
    },
    {
        key: 'powered_on', label: 'Powered On', filter: 'number', numeric: true,
        placeholder: (config) => config.powered_on_hours_unit === 'device_hours' ? '>40000' : '>5',
        filterHint: (config) => config.powered_on_hours_unit === 'device_hours' ? 'hours' : 'years',
        cell: poweredOnCell
    },
    {
        key: 'updated', label: 'Last Updated', filter: 'number',
        placeholder: () => '>7 days ago',
        filterHint: () => 'days ago',
        filterValue: daysAgo,
        cell: updatedCell
    },
]

export type NumberPredicate = (value: number) => boolean

/**
 * Parses "40", "=40", ">40", ">=40", "<40" and "<=40". Returns null when the text is none of these.
 * Equality ignores the decimals that were not typed, so 5 finds 5.0 up to 5.9.
 */
export function parseNumberFilter(filter: string): NumberPredicate | null {
    const match = /^\s*(<=|>=|<|>|=)?\s*(-?\d+(?:\.(\d+))?)\s*$/.exec(filter)
    if (!match) {
        return null
    }
    const limit = Number(match[2])
    switch (match[1]) {
        case '<':
            return value => value < limit
        case '<=':
            return value => value <= limit
        case '>':
            return value => value > limit
        case '>=':
            return value => value >= limit
        default:
            const scale = 10 ** (match[3] || '').length
            return value => Math.floor(value * scale) === Math.round(limit * scale)
    }
}

const collator = new Intl.Collator('en', {numeric: true, sensitivity: 'base'})

/**
 * Compares two cells. Cells without data go last in both directions.
 */
export function compareCells(a: GridCell, b: GridCell, direction: 'asc' | 'desc'): number {
    if (a.value === null || b.value === null) {
        return (a.value === null ? 1 : 0) - (b.value === null ? 1 : 0)
    }
    const order = typeof a.value === 'number' && typeof b.value === 'number'
        ? a.value - b.value
        : collator.compare(`${a.value}`, `${b.value}`)
    return direction === 'desc' ? -order : order
}

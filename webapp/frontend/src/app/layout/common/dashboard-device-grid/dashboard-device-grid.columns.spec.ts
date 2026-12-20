import {appConfig, AppConfig} from 'app/core/config/app.config';
import {DeviceSummaryModel} from 'app/core/models/device-summary-model';
import {compareCells, GRID_COLUMNS, GridCell, parseNumberFilter} from './dashboard-device-grid.columns';

describe('dashboard device grid columns', () => {
    const cell = (key: string, summary: any, config: AppConfig = {}): GridCell =>
        GRID_COLUMNS.find(column => column.key === key).cell(summary as DeviceSummaryModel, {...appConfig, ...config})

    describe('status', () => {
        const smart = {collector_date: '2026-01-01T00:00:00Z'}

        it('should tell which threshold failed', () => {
            const status = cell('status', {device: {device_status: 2}, smart})
            expect(status.text).toEqual('Failed')
            expect(status.tooltip).toEqual('failed: scrutiny')
        });

        it('should respect the status threshold setting', () => {
            expect(cell('status', {device: {device_status: 2}, smart}, {metrics: {status_threshold: 1}}).text).toEqual('Passed')
        });

        it('should show devices without smart data as such', () => {
            expect(cell('status', {device: {device_status: 0}}).text).toEqual('No Data')
        });
    });

    describe('device', () => {
        const device = {device_name: 'bus/0', device_type: 'megaraid,4', model_name: 'model', device_serial_id: 'ata-serial'}

        it('should leave out the model, which has its own column', () => {
            expect(cell('device', {device}).text).toEqual('/dev/bus/0 - megaraid,4')
        });

        it('should prefer the friendly name', () => {
            expect(cell('device', {device: {...device, friendly_name: 'Bay 4'}}).text).toEqual('Bay 4')
        });

        it('should respect the dashboard display setting, and fall back to the name', () => {
            expect(cell('device', {device}, {dashboard_display: 'serial_id'}).text).toEqual('/by-id/ata-serial')
            expect(cell('device', {device}, {dashboard_display: 'label'}).text).toEqual('/dev/bus/0 - megaraid,4')
        });
    });

    it('should convert the temperature', () => {
        const summary = {device: {}, smart: {collector_date: '2026-01-01T00:00:00Z', temp: 30}}
        expect(cell('temp', summary)).toEqual({value: 30, text: '30°C'})
        expect(cell('temp', summary, {temperature_unit: 'fahrenheit'})).toEqual({value: 86, text: '86°F'})
    });

    it('should show the power on time in the configured unit', () => {
        const summary = {device: {}, smart: {power_on_hours: 62897}}
        expect(cell('powered_on', summary).text).toEqual('7.1 years')
        expect(cell('powered_on', summary, {powered_on_hours_unit: 'device_hours'})).toEqual({value: 62897, text: '62897 hours'})
    });

    it('should show the power on time of new devices in days', () => {
        expect(cell('powered_on', {device: {}, smart: {power_on_hours: 240}}).text).toEqual('10 days')
    });

    it('should not have values for missing data', () => {
        for (const key of ['host', 'serial', 'capacity', 'rpm', 'temp', 'powered_on', 'updated']) {
            expect(cell(key, {device: {}})).withContext(key).toEqual({value: null, text: '--'})
        }
    });

    describe('#parseNumberFilter()', () => {
        it('should support comparisons', () => {
            expect(parseNumberFilter('>40')(40)).toBeFalse()
            expect(parseNumberFilter('>= 40')(40)).toBeTrue()
            expect(parseNumberFilter('<40')(39.9)).toBeTrue()
            expect(parseNumberFilter(' <=40 ')(40.1)).toBeFalse()
        });

        it('should ignore the decimals that were not typed', () => {
            expect(parseNumberFilter('7')(7.18)).toBeTrue()
            expect(parseNumberFilter('7')(8)).toBeFalse()
            expect(parseNumberFilter('=7.1')(7.18)).toBeTrue()
            expect(parseNumberFilter('7.2')(7.18)).toBeFalse()
        });

        it('should reject anything else', () => {
            for (const filter of ['', '>', 'abc', '4x', '> 4 5']) {
                expect(parseNumberFilter(filter)).withContext(filter).toBeNull()
            }
        });
    });

    describe('#compareCells()', () => {
        const sorted = (values: any[], direction: 'asc' | 'desc') =>
            values.map(value => ({value, text: ''})).sort((a, b) => compareCells(a, b, direction)).map(({value}) => value)

        it('should sort numbers inside text by their value', () => {
            expect(sorted(['megaraid,10', 'megaraid,2', 'megaraid,1'], 'asc')).toEqual(['megaraid,1', 'megaraid,2', 'megaraid,10'])
        });

        it('should keep missing values last in both directions', () => {
            expect(sorted([null, 2, 1], 'asc')).toEqual([1, 2, null])
            expect(sorted([null, 1, 2], 'desc')).toEqual([2, 1, null])
        });
    });
});

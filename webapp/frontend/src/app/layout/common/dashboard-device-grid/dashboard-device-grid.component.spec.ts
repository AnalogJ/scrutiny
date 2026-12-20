import {ComponentFixture, TestBed} from '@angular/core/testing';
import {NO_ERRORS_SCHEMA} from '@angular/core';
import {MatSortModule} from '@angular/material/sort';
import {MatTableModule} from '@angular/material/table';
import {NoopAnimationsModule} from '@angular/platform-browser/animations';
import {RouterTestingModule} from '@angular/router/testing';
import {of} from 'rxjs';
import {appConfig} from 'app/core/config/app.config';
import {ScrutinyConfigService} from 'app/core/config/scrutiny-config.service';
import {DeviceSummaryModel} from 'app/core/models/device-summary-model';
import {DashboardViewStateService} from 'app/modules/dashboard/dashboard-view-state.service';
import {SharedModule} from 'app/shared/shared.module';
import {DashboardDeviceGridComponent} from './dashboard-device-grid.component';

describe('DashboardDeviceGridComponent', () => {
    let component: DashboardDeviceGridComponent;
    let fixture: ComponentFixture<DashboardDeviceGridComponent>;

    const summary = (uuid: string, host: string, device: object, temp: number): DeviceSummaryModel => ({
        device: {scrutiny_uuid: uuid, host_id: host, device_name: uuid, device_status: 0, model_name: 'WDC', ...device},
        smart: {collector_date: new Date().toISOString(), temp, power_on_hours: 1000}
    } as DeviceSummaryModel)

    const column = (key: string) => component.columns.find(c => c.key === key)
    const uuids = () => component.rows.map(row => row.device.scrutiny_uuid)
    const bodyRows = () => fixture.nativeElement.querySelectorAll('tr.mat-row')

    const createComponent = () => {
        fixture = TestBed.createComponent(DashboardDeviceGridComponent)
        component = fixture.componentInstance
        component.summaryData = {
            sda: summary('sda', 'nas', {}, 30),
            sdb: summary('sdb', 'nas', {device_status: 1, model_name: 'Seagate'}, 45),
            sdc: summary('sdc', 'backup', {}, 38),
            sdd: summary('sdd', 'old', {archived: true}, 20),
        }
        component.ngOnChanges()
        fixture.detectChanges()
    }

    beforeEach(() => {
        TestBed.configureTestingModule({
            imports: [MatSortModule, MatTableModule, NoopAnimationsModule, RouterTestingModule, SharedModule],
            providers: [{provide: ScrutinyConfigService, useValue: {config$: of(appConfig)}}],
            declarations: [DashboardDeviceGridComponent],
            schemas: [NO_ERRORS_SCHEMA]
        })
        createComponent()
    });

    it('should show one row per device, failed devices first', () => {
        expect(bodyRows().length).toEqual(3)
        expect(uuids()).toEqual(['sdb', 'sdc', 'sda'])
    });

    it('should sort when a column header is clicked', () => {
        const header = fixture.nativeElement.querySelector('th.mat-column-temp .mat-sort-header-container')
        header.click()
        expect(uuids()).toEqual(['sda', 'sdc', 'sdb'])
        header.click()
        expect(uuids()).toEqual(['sdb', 'sdc', 'sda'])
    });

    it('should combine the filters', () => {
        component.onFilterChange(column('host'), 'nas')
        expect(uuids()).toEqual(['sdb', 'sda'])
        component.onFilterChange(column('model'), 'seag')
        expect(uuids()).toEqual(['sdb'])
        component.onFilterChange(column('temp'), '<40')
        expect(uuids()).toEqual([])
        component.clearFilters()
        expect(uuids().length).toEqual(3)
    });

    it('should ignore an unfinished number filter', () => {
        component.onFilterChange(column('temp'), '>')
        expect(component.isFilterInvalid(column('temp'))).toBeTrue()
        expect(uuids().length).toEqual(3)
    });

    it('should sort by update time, and filter by how many days ago it was', () => {
        component.summaryData.sda.smart.collector_date = new Date(Date.now() - 10 * 24 * 60 * 60 * 1000).toISOString()
        component.ngOnChanges()
        component.onSortChange({active: 'updated', direction: 'asc'})
        expect(uuids()[0]).toEqual('sda')
        component.onFilterChange(column('updated'), '>7')
        expect(uuids()).toEqual(['sda'])
    });

    it('should only show archived devices when asked to', () => {
        component.showArchived = true
        component.ngOnChanges()
        expect(uuids()).toContain('sdd')
        expect(component.filterOptions.host).toEqual(['backup', 'nas', 'old'])
    });

    it('should drop a select filter when its choice is gone', () => {
        component.showArchived = true
        component.ngOnChanges()
        component.onFilterChange(column('host'), 'old')
        component.showArchived = false
        component.ngOnChanges()
        expect(uuids().length).toEqual(3)
    });

    it('should remove a device after it has been deleted', () => {
        component.deviceDeleted.subscribe(uuid => delete component.summaryData[uuid])
        component.onDeviceDeleted('sda')
        expect(uuids()).toEqual(['sdb', 'sdc'])
    });

    it('should keep the sort and the filters when coming back to the dashboard', () => {
        component.onFilterChange(column('host'), 'nas')
        component.onSortChange({active: 'temp', direction: 'desc'})
        fixture.destroy()
        createComponent()
        expect(uuids()).toEqual(['sdb', 'sda'])
        expect(TestBed.inject(DashboardViewStateService).gridSort.active).toEqual('temp')
    });
});

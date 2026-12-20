import {NgModule} from '@angular/core';
import {RouterModule} from '@angular/router';
import {MatSortModule} from '@angular/material/sort';
import {MatTableModule} from '@angular/material/table';
import {SharedModule} from 'app/shared/shared.module';
import {DashboardDeviceModule} from 'app/layout/common/dashboard-device/dashboard-device.module';
import {DashboardDeviceGridComponent} from './dashboard-device-grid.component';

@NgModule({
    declarations: [
        DashboardDeviceGridComponent
    ],
    imports: [
        RouterModule.forChild([]),
        MatSortModule,
        MatTableModule,
        SharedModule,
        DashboardDeviceModule
    ],
    exports: [
        DashboardDeviceGridComponent,
    ],
    providers: []
})
export class DashboardDeviceGridModule {
}

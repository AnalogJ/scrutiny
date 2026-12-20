import {NgModule} from '@angular/core';
import {RouterModule} from '@angular/router';
import {MatButtonModule} from '@angular/material/button';
import {MatIconModule} from '@angular/material/icon';
import {SharedModule} from 'app/shared/shared.module';
import {DashboardDeviceComponent} from 'app/layout/common/dashboard-device/dashboard-device.component'
import {DashboardDeviceMenuComponent} from 'app/layout/common/dashboard-device/dashboard-device-menu.component';
import {dashboardRoutes} from '../../../modules/dashboard/dashboard.routing';
import {MatMenuModule} from '@angular/material/menu';
import {DashboardDeviceDeleteDialogModule} from 'app/layout/common/dashboard-device-delete-dialog/dashboard-device-delete-dialog.module';
import {DashboardDeviceArchiveDialogModule} from '../dashboard-device-archive-dialog/dashboard-device-archive-dialog.module';

@NgModule({
    declarations: [
        DashboardDeviceComponent,
        DashboardDeviceMenuComponent
    ],
    imports: [
        RouterModule.forChild([]),
        RouterModule.forChild(dashboardRoutes),
        MatButtonModule,
        MatIconModule,
        MatMenuModule,
        SharedModule,
        DashboardDeviceDeleteDialogModule,
        DashboardDeviceArchiveDialogModule
    ],
    exports: [
        DashboardDeviceComponent,
        DashboardDeviceMenuComponent,
    ],
    providers: []
})
export class DashboardDeviceModule {
}

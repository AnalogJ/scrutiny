import {Component, EventEmitter, Input, OnDestroy, OnInit, Output} from '@angular/core';
import {MatDialog} from '@angular/material/dialog';
import {Subject} from 'rxjs';
import {takeUntil} from 'rxjs/operators';
import {AppConfig} from 'app/core/config/app.config';
import {ScrutinyConfigService} from 'app/core/config/scrutiny-config.service';
import {DashboardDeviceDeleteDialogComponent} from 'app/layout/common/dashboard-device-delete-dialog/dashboard-device-delete-dialog.component';
import {DeviceTitlePipe} from 'app/shared/device-title.pipe';
import {DeviceModel} from 'app/core/models/device-model';
import {DashboardDeviceArchiveDialogComponent} from '../dashboard-device-archive-dialog/dashboard-device-archive-dialog.component';
import {DashboardDeviceArchiveDialogService} from '../dashboard-device-archive-dialog/dashboard-device-archive-dialog.service';

/**
 * The actions menu of a device, shared by the dashboard tiles and the dashboard grid
 */
@Component({
    selector: 'app-dashboard-device-menu',
    templateUrl: './dashboard-device-menu.component.html'
})
export class DashboardDeviceMenuComponent implements OnInit, OnDestroy {

    constructor(
        private _configService: ScrutinyConfigService,
        private _archiveService: DashboardDeviceArchiveDialogService,
        public dialog: MatDialog,
    ) {
        // Set the private defaults
        this._unsubscribeAll = new Subject();
    }

    @Input() device: DeviceModel;
    @Output() deviceArchived = new EventEmitter<string>();
    @Output() deviceUnarchived = new EventEmitter<string>();
    @Output() deviceDeleted = new EventEmitter<string>();

    config: AppConfig;

    private _unsubscribeAll: Subject<void>;

    ngOnInit(): void {
        // Subscribe to config changes
        this._configService.config$
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe((config: AppConfig) => {
                this.config = config;
            });
    }

    ngOnDestroy(): void {
        this._unsubscribeAll.next();
        this._unsubscribeAll.complete();
    }

    openArchiveDialog(): void {
        if(this.device.archived){
            this._archiveService.unarchiveDevice(this.device.scrutiny_uuid).subscribe((result) => {
                if(result) {
                    this.deviceUnarchived.emit(this.device.scrutiny_uuid)
                }
            })
            return;
        }
        const dialogRef = this.dialog.open(DashboardDeviceArchiveDialogComponent, {
            data: {
                scrutiny_uuid: this.device.scrutiny_uuid,
                title: DeviceTitlePipe.deviceTitleWithFallback(this.device, this.config.dashboard_display)
            }
        });
        dialogRef.afterClosed().subscribe(result => {
            if(result) {
                this.deviceArchived.emit(this.device.scrutiny_uuid);
            }
        })
    }

    openDeleteDialog(): void {
        const dialogRef = this.dialog.open(DashboardDeviceDeleteDialogComponent, {
            // width: '250px',
            data: {
                scrutiny_uuid: this.device.scrutiny_uuid,
                title: DeviceTitlePipe.deviceTitleWithFallback(this.device, this.config.dashboard_display)
            }
        });

        dialogRef.afterClosed().subscribe(result => {
            console.log('The dialog was closed', result);
            if (result?.success) {
                this.deviceDeleted.emit(this.device.scrutiny_uuid)
            }
        });
    }
}

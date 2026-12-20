import {Component, EventEmitter, Input, OnChanges, OnDestroy, OnInit, Output} from '@angular/core';
import {Sort} from '@angular/material/sort';
import {Subject} from 'rxjs';
import {takeUntil} from 'rxjs/operators';
import {AppConfig} from 'app/core/config/app.config';
import {ScrutinyConfigService} from 'app/core/config/scrutiny-config.service';
import {DeviceModel} from 'app/core/models/device-model';
import {DeviceSummaryModel} from 'app/core/models/device-summary-model';
import {DashboardViewStateService} from 'app/modules/dashboard/dashboard-view-state.service';
import {compareCells, GRID_COLUMNS, GridCell, GridColumn, parseNumberFilter} from './dashboard-device-grid.columns';

export interface GridRow {
    device: DeviceModel;
    cells: { [column: string]: GridCell };
}

// the column and direction for each value of the "dashboard_sort" setting
const DEFAULT_SORTS: { [dashboardSort: string]: Sort } = {
    status: {active: 'status', direction: 'asc'},
    title: {active: 'device', direction: 'asc'},
    age: {active: 'powered_on', direction: 'asc'},
}

@Component({
    selector: 'app-dashboard-device-grid',
    templateUrl: './dashboard-device-grid.component.html',
    styleUrls: ['./dashboard-device-grid.component.scss']
})
export class DashboardDeviceGridComponent implements OnInit, OnChanges, OnDestroy {

    constructor(
        private _configService: ScrutinyConfigService,
        private _viewState: DashboardViewStateService,
    ) {
        // Set the private defaults
        this._unsubscribeAll = new Subject();
    }

    @Input() summaryData: { [key: string]: DeviceSummaryModel };
    @Input() showArchived: boolean;
    @Output() deviceArchived = new EventEmitter<string>();
    @Output() deviceUnarchived = new EventEmitter<string>();
    @Output() deviceDeleted = new EventEmitter<string>();

    config: AppConfig;

    readonly columns: GridColumn[] = GRID_COLUMNS;
    readonly columnKeys = [...GRID_COLUMNS.map(column => column.key), 'actions'];
    readonly filterKeys = this.columnKeys.map(key => `filter_${key}`);

    allRows: GridRow[] = [];
    // the rows left after filtering, in display order
    rows: GridRow[] = [];
    // the choices of each select filter
    filterOptions: { [column: string]: string[] } = {};

    private _unsubscribeAll: Subject<void>;

    // -----------------------------------------------------------------------------------------------------
    // @ Lifecycle hooks
    // -----------------------------------------------------------------------------------------------------

    ngOnInit(): void {
        // Subscribe to config changes
        this._configService.config$
            .pipe(takeUntil(this._unsubscribeAll))
            .subscribe((config: AppConfig) => {
                this.config = config;
                this.refresh()
            });
    }

    ngOnChanges(): void {
        this.refresh()
    }

    ngOnDestroy(): void {
        this._unsubscribeAll.next();
        this._unsubscribeAll.complete();
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Accessors
    // -----------------------------------------------------------------------------------------------------

    get filters(): { [column: string]: string } {
        return this._viewState.gridFilters
    }

    get sort(): Sort {
        return this._viewState.gridSort || DEFAULT_SORTS[this.config?.dashboard_sort] || DEFAULT_SORTS.status
    }

    get hasFilters(): boolean {
        return this.columns.some(column => !!this.filters[column.key])
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Public methods
    // -----------------------------------------------------------------------------------------------------

    /**
     * Rebuild the rows from the summary data, which the dashboard changes in place
     */
    refresh(): void {
        if (!this.config || !this.summaryData) {
            return
        }

        this.allRows = Object.values(this.summaryData)
            .filter(summary => this.showArchived || !summary.device.archived)
            .map(summary => {
                const cells = {}
                for (const column of this.columns) {
                    cells[column.key] = column.cell(summary, this.config)
                }
                return {device: summary.device, cells}
            })

        for (const column of this.columns.filter(({filter}) => filter === 'select')) {
            const cells = this.allRows.map(row => row.cells[column.key]).sort((a, b) => compareCells(a, b, 'asc'))
            const options = [...new Set(cells.map(cell => cell.text))]
            this.filterOptions[column.key] = options
            // a choice that is gone can't be shown as selected, so it would filter without being visible
            if (!options.includes(this.filters[column.key])) {
                this.filters[column.key] = ''
            }
        }

        this.updateRows()
    }

    updateRows(): void {
        const predicates = this.columns
            .map(column => this._filterPredicate(column))
            .filter(predicate => !!predicate)
        const {active, direction} = this.sort

        this.rows = this.allRows
            .filter(row => predicates.every(predicate => predicate(row)))
            .sort((a, b) => compareCells(a.cells[active], b.cells[active], direction || 'asc')
                || compareCells(a.cells.host, b.cells.host, 'asc')
                || compareCells(a.cells.device, b.cells.device, 'asc'))
    }

    onSortChange(sort: Sort): void {
        this._viewState.gridSort = sort
        this.updateRows()
    }

    onFilterChange(column: GridColumn, filter: string): void {
        this.filters[column.key] = filter
        this.updateRows()
    }

    clearFilters(): void {
        this._viewState.gridFilters = {}
        // the select filters need a value for their "All" choice
        this.refresh()
    }

    isFilterInvalid(column: GridColumn): boolean {
        const filter = this.filters[column.key]
        return column.filter === 'number' && !!filter?.trim() && !parseNumberFilter(filter)
    }

    onDeviceArchived(scrutinyUuid: string): void {
        this.deviceArchived.emit(scrutinyUuid)
        this.refresh()
    }

    onDeviceUnarchived(scrutinyUuid: string): void {
        this.deviceUnarchived.emit(scrutinyUuid)
        this.refresh()
    }

    onDeviceDeleted(scrutinyUuid: string): void {
        this.deviceDeleted.emit(scrutinyUuid)
        this.refresh()
    }

    trackByDevice(index: number, row: GridRow): string {
        return row.device.scrutiny_uuid
    }

    // -----------------------------------------------------------------------------------------------------
    // @ Private methods
    // -----------------------------------------------------------------------------------------------------

    /**
     * The test a row has to pass for this column, or null when the column isn't filtered
     */
    private _filterPredicate({key, filter: type, filterValue}: GridColumn): ((row: GridRow) => boolean) | null {
        const filter = this.filters[key]
        if (!filter?.trim()) {
            return null
        }
        switch (type) {
            case 'select':
                return row => row.cells[key].text === filter
            case 'number':
                const matches = parseNumberFilter(filter)
                return matches && (row => {
                    const value = row.cells[key].value as number
                    return value !== null && matches(filterValue ? filterValue(value) : value)
                })
            default:
                const needle = filter.trim().toLowerCase()
                return row => row.cells[key].text.toLowerCase().includes(needle)
        }
    }
}

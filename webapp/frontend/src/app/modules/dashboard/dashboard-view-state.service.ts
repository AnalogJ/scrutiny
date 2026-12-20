import {Injectable} from '@angular/core';
import {Sort} from '@angular/material/sort';

export type DashboardView = 'tiles' | 'grid'

const VIEW_STORAGE_KEY = 'scrutiny.dashboard_view'

/**
 * Remembers how the dashboard is being looked at.
 * The view is kept per browser. The grid's sort and filters only live until the page is reloaded, so that they are
 * still there when coming back from a device's details.
 */
@Injectable({
    providedIn: 'root'
})
export class DashboardViewStateService {
    gridSort: Sort = null;
    gridFilters: { [column: string]: string } = {};

    private _view: DashboardView;

    constructor() {
        this._view = this._storedView()
    }

    get view(): DashboardView {
        return this._view
    }

    set view(value: DashboardView) {
        this._view = value
        try {
            localStorage.setItem(VIEW_STORAGE_KEY, value)
        } catch {
            // storage can be blocked by the browser, the view then lasts until the page is reloaded
        }
    }

    private _storedView(): DashboardView {
        try {
            return localStorage.getItem(VIEW_STORAGE_KEY) === 'grid' ? 'grid' : 'tiles'
        } catch {
            return 'tiles'
        }
    }
}

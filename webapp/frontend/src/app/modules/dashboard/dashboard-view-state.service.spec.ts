import {DashboardViewStateService} from './dashboard-view-state.service';

describe('DashboardViewStateService', () => {
    beforeEach(() => localStorage.removeItem('scrutiny.dashboard_view'));
    afterEach(() => localStorage.removeItem('scrutiny.dashboard_view'));

    it('should default to the tiles', () => {
        expect(new DashboardViewStateService().view).toEqual('tiles')
    });

    it('should remember the view', () => {
        new DashboardViewStateService().view = 'grid'
        expect(new DashboardViewStateService().view).toEqual('grid')
    });

    it('should still work when storage is blocked', () => {
        spyOn(Storage.prototype, 'getItem').and.throwError('blocked')
        spyOn(Storage.prototype, 'setItem').and.throwError('blocked')
        const service = new DashboardViewStateService()
        service.view = 'grid'
        expect(service.view).toEqual('grid')
    });
});

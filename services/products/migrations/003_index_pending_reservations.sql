create index stock_reservations_pending_expiry
    on stock_reservations (expires_at)
    where status = 'pending';

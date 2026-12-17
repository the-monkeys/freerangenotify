import React, { useState, useMemo, useRef, useEffect } from 'react';
import { useDebounce } from '../hooks/use-debounce';
import SearchInputWithClear from './SearchInput';
import { useApiQuery } from '../hooks/use-api-query';
import { usersAPI } from '../services/api';
import type { User, CreateUserRequest } from '../types';
import { parseSubscriberCSV, SUBSCRIBER_CSV_MAX_BYTES } from '../lib/subscriber-csv';
import { extractErrorMessage } from '../lib/utils';
import { Button } from './ui/button';
import { Card, CardContent, CardHeader, CardTitle } from './ui/card';
import { Input } from './ui/input';
import { Label } from './ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from './ui/table';
import { Checkbox } from './ui/checkbox';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from './ui/select';
import { Pagination } from './Pagination';
import ConfirmDeleteDialog from './ConfirmDeleteDialog';
import { PhoneInput } from './PhoneInput';
import { toast } from 'sonner';
import { Edit, Trash2, Upload, Download } from 'lucide-react';

const getBrowserTimezone = () => Intl.DateTimeFormat().resolvedOptions().timeZone;

const TIMEZONES_BASE = [
    'UTC', 'America/New_York', 'America/Chicago', 'America/Denver',
    'America/Los_Angeles', 'America/Toronto', 'Europe/London',
    'Europe/Paris', 'Europe/Berlin', 'Asia/Tokyo', 'Asia/Shanghai',
    'Asia/Kolkata', 'Asia/Dubai', 'Australia/Sydney', 'Pacific/Auckland',
];

const getTimezones = (): string[] => {
    const browser = getBrowserTimezone();
    if (TIMEZONES_BASE.includes(browser)) return TIMEZONES_BASE;
    return [browser, ...TIMEZONES_BASE];
};

const LANGUAGES = [
    { code: 'en', label: 'English' },
    { code: 'es', label: 'Spanish' },
    { code: 'fr', label: 'French' },
    { code: 'de', label: 'German' },
    { code: 'pt', label: 'Portuguese' },
    { code: 'zh', label: 'Chinese' },
    { code: 'ja', label: 'Japanese' },
    { code: 'ko', label: 'Korean' },
    { code: 'ar', label: 'Arabic' },
    { code: 'hi', label: 'Hindi' },
];

interface AppUsersProps {
    apiKey: string;
    appId: string;
    canWrite?: boolean;
}

const AppUsers: React.FC<AppUsersProps> = ({ apiKey, appId, canWrite = true }) => {
    const [showAddForm, setShowAddForm] = useState(false);
    const [editingUser, setEditingUser] = useState<string | null>(null);
    const [page, setPage] = useState(1);
    const [pageSize] = useState(20);
    const [searchInput, setSearchInput] = useState('');
    const debouncedSearch = useDebounce(searchInput, 300);

    useEffect(() => {
        setPage(1);
    }, [debouncedSearch]);
    const [deleteTarget, setDeleteTarget] = useState<User | null>(null);
    const [deleteLoading, setDeleteLoading] = useState(false);
    const fileInputRef = useRef<HTMLInputElement>(null);
    const [uploadingCSV, setUploadingCSV] = useState(false);
    const [savingUser, setSavingUser] = useState(false);
    const subscriberSaveInFlight = useRef(false);
    const [importProgress, setImportProgress] = useState('');

    const {
        data: usersData,
        loading,
        refetch: fetchUsers
    } = useApiQuery(
        () => usersAPI.list(apiKey, page, pageSize, debouncedSearch),
        [apiKey, page, pageSize, debouncedSearch],
        {
            cacheKey: `users-${apiKey}-${page}-${debouncedSearch}`,
            staleTime: 60000 // 1 minute
        }
    );

    const users = useMemo(() => usersData?.users || [], [usersData]);
    const totalCount = useMemo(() => usersData?.total_count || 0, [usersData]);
    const [formData, setFormData] = useState<CreateUserRequest>({
        email: '',
        full_name: '',
        phone: '',
        external_id: '',
        timezone: getBrowserTimezone(),
        language: 'en',
        preferences: {
            email_enabled: true,
            push_enabled: true,
            sms_enabled: true,
            dnd: false,
            daily_limit: 0,
            quiet_hours: {
                enabled: false,
                start: '',
                end: ''
            }
        }
    });



    const handleUpdateUser = async (e: React.FormEvent) => {
        e.preventDefault();
        if (subscriberSaveInFlight.current) return;
        subscriberSaveInFlight.current = true;
        setSavingUser(true);
        try {
            if (editingUser) {
                // Update
                const updatePayload: any = {
                    external_id: formData.external_id,
                    full_name: formData.full_name,
                    email: formData.email,
                    phone: formData.phone,
                    timezone: formData.timezone,
                    language: formData.language,
                    preferences: formData.preferences,
                };
                await usersAPI.update(apiKey, editingUser, updatePayload);
                setEditingUser(null);
            } else {
                // Create
                await usersAPI.create(apiKey, formData);
            }
            setShowAddForm(false);
            setFormData({
                email: '',
                full_name: '',
                phone: '',
                external_id: '',
                timezone: getBrowserTimezone(),
                language: 'en',
                preferences: {
                    email_enabled: true,
                    push_enabled: true,
                    sms_enabled: true,
                    dnd: false,
                    daily_limit: 0,
                    quiet_hours: {
                        enabled: false,
                        start: '',
                        end: ''
                    }
                }
            });
            fetchUsers();
            toast.success(editingUser ? 'User updated successfully!' : 'User created successfully!');
        } catch (error) {
            console.error('Failed to save user:', error);
            toast.error(extractErrorMessage(error, 'Failed to save user'));
        } finally {
            subscriberSaveInFlight.current = false;
            setSavingUser(false);
        }
    };

    const handleEditClick = (user: User) => {
        setEditingUser(user.user_id);
        const qh = user.preferences?.quiet_hours;
        setFormData({
            user_id: user.user_id,
            external_id: user.external_id || '',
            full_name: user.full_name || '',
            email: user.email,
            phone: user.phone || '',
            timezone: user.timezone || getBrowserTimezone(),
            language: user.language || 'en',
            preferences: {
                ...user.preferences,
                dnd: user.preferences?.dnd ?? false,
                daily_limit: user.preferences?.daily_limit ?? 0,
                quiet_hours: {
                    ...qh,
                    enabled: qh?.enabled ?? !!(qh?.start || qh?.end),
                    start: qh?.start || '',
                    end: qh?.end || '',
                }
            }
        });
        setShowAddForm(true);
    };

    const handleDeleteUser = (user: User) => {
        setDeleteTarget(user);
    };

    const handleConfirmDeleteUser = async () => {
        if (!deleteTarget) return;
        setDeleteLoading(true);
        try {
            await usersAPI.delete(apiKey, deleteTarget.user_id);
            fetchUsers();
            setDeleteTarget(null);
            toast.success('User deleted successfully');
        } catch (error) {
            console.error('Failed to delete user:', error);
            toast.error(extractErrorMessage(error, 'Failed to delete user'));
        } finally {
            setDeleteLoading(false);
        }
    };

    const handleCSVUpload = async (event: React.ChangeEvent<HTMLInputElement>) => {
        const file = event.target.files?.[0];
        if (!file || uploadingCSV) return;
        setUploadingCSV(true);
        let completed = 0, created = 0, updated = 0, skipped = 0, failed = 0, total = 0;
        const errors: string[] = [];
        const summary = () => `${created} created, ${updated} updated, ${skipped} skipped, ${failed} failed`;
        try {
            if (file.size > SUBSCRIBER_CSV_MAX_BYTES) throw new Error('CSV must be 10 MB or smaller.');
            const chunks = parseSubscriberCSV(await file.text(), getBrowserTimezone());
            total = chunks.reduce((count, chunk) => count + chunk.length, 0);
            for (const chunk of chunks) {
                setImportProgress(`Importing ${completed} / ${total} rows: ${summary()}.`);
                const res = await usersAPI.bulkCreate(apiKey, { upsert: false, skip_existing: true, users: chunk.map(r => r.user) });
                const rowErrors = res.errors ?? [];
                if (![res.created, res.updated, res.skipped].every(n => Number.isInteger(n) && n >= 0) ||
                    res.total !== chunk.length || res.created + res.updated + res.skipped + rowErrors.length !== chunk.length ||
                    rowErrors.some(e => !Number.isInteger(e.index) || e.index < 0 || e.index >= chunk.length)) {
                    throw new Error('Server returned incomplete import results. Check this batch before retrying.');
                }
                created += res.created; updated += res.updated; skipped += res.skipped; failed += rowErrors.length;
                for (const error of rowErrors) if (errors.length < 50) errors.push(`Row ${chunk[error.index].row}: ${error.message}`);
                completed += chunk.length;
            }
            setImportProgress(`Import complete (${completed} / ${total} rows): ${summary()}.${errors.length ? '\n' + errors.join('\n') : ''}`);
            if (failed) toast.warning(`Import completed with ${failed} failed rows. See import results.`);
            else toast.success(`Import successful: ${summary()}.`);
        } catch (err) {
            const message = extractErrorMessage(err, 'Failed to parse or upload CSV');
            setImportProgress(total
                ? `Import stopped after ${completed} / ${total} confirmed rows: ${summary()}. The current batch may have been written; check subscribers before retrying. ${message}${errors.length ? '\n' + errors.join('\n') : ''}`
                : message);
            toast.error(message);
        } finally {
            if (completed || total) fetchUsers();
            setUploadingCSV(false);
            if (fileInputRef.current) fileInputRef.current.value = '';
        }
    };

    const handleDownloadCSVTemplate = () => {
        const csvContent = "email,full_name,phone,external_id\nuser1@example.com,John Doe,+15550100,ext_123\nuser2@example.com,Jane Smith,,ext_124\n";
        const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
        const url = URL.createObjectURL(blob);
        const link = document.createElement('a');
        link.href = url;
        link.setAttribute('download', 'users_import_template.csv');
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
        URL.revokeObjectURL(url);
    };

    const isInitialLoad = loading && usersData === null;

    return (
        <Card>
            <CardHeader>
                <div className="flex flex-col sm:flex-row sm:justify-between sm:items-center gap-3">
                    <CardTitle>Application Users</CardTitle>
                    <div className="grid grid-cols-1 gap-2 sm:flex sm:flex-wrap sm:items-center sm:justify-end">
                        <Button
                            variant="ghost"
                            size="sm"
                            className="max-lg:min-h-11"
                            onClick={handleDownloadCSVTemplate}
                            title="Download CSV template"
                        >
                            <Download className="h-4 w-4 mr-1" />
                            CSV Template
                        </Button>
                        {canWrite && <>
                        <input
                            type="file"
                            accept=".csv"
                            className="hidden"
                            ref={fileInputRef}
                            onChange={handleCSVUpload}
                        />
                        <Button
                            variant="outline"
                            size="sm"
                            className="max-lg:min-h-11"
                            onClick={() => fileInputRef.current?.click()}
                            disabled={uploadingCSV || savingUser}
                        >
                            <Upload className="h-4 w-4 mr-1" />
                            {uploadingCSV ? 'Importing...' : 'Import CSV'}
                        </Button>
                        <Button
                            size="sm"
                            className="max-lg:min-h-11"
                            disabled={savingUser}
                            onClick={() => {
                                setShowAddForm(!showAddForm);
                                if (!showAddForm) {
                                    setEditingUser(null);
                                    setFormData({
                                        email: '',
                                        full_name: '',
                                        phone: '',
                                        external_id: '',
                                        timezone: getBrowserTimezone(),
                                        language: 'en',
                                        preferences: {
                                            email_enabled: true,
                                            push_enabled: true,
                                            sms_enabled: true,
                                            dnd: false,
                                            daily_limit: 0,
                                            quiet_hours: { enabled: false, start: '', end: '' }
                                        }
                                    });
                                }
                            }}
                        >
                            {showAddForm ? 'Cancel' : 'Add User'}
                        </Button>
                        </>}
                    </div>
                </div>
            </CardHeader>
            <CardContent>
                {importProgress && <p role="status" aria-label="CSV import progress" className="mb-4 whitespace-pre-wrap text-sm">{importProgress}</p>}
                <SearchInputWithClear
                    className="mb-4 max-w-md [&>button]:right-0 [&>button]:grid [&>button]:size-11 [&>button]:place-items-center"
                    inputClassName="min-h-11 pr-11 [&::-webkit-search-cancel-button]:hidden"
                    type="search"
                    placeholder="Find subscribers"
                    ariaLabel="Search subscribers by email, name, ID or phone"
                    value={searchInput}
                    onChange={setSearchInput}
                    showSearchIcon
                />
                {canWrite && showAddForm && (
                    <form onSubmit={handleUpdateUser} aria-busy={savingUser} className="mb-8 min-w-0 bg-muted p-3 sm:p-6 rounded border border-border">
                        <fieldset disabled={savingUser} className="min-w-0 space-y-4 [&_[data-slot=input]]:min-h-11 [&_label.cursor-pointer]:min-h-11">
                        <h4 className="text-lg font-semibold mb-4">{editingUser ? 'Edit User' : 'Add New User'}</h4>
                        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                            <div className="space-y-2">
                                <Label htmlFor="user_id">Custom User ID (Internal)</Label>
                                <Input
                                    id="user_id"
                                    type="text"
                                    value={formData.user_id || ''}
                                    onChange={(e) => setFormData({ ...formData, user_id: e.target.value })}
                                    placeholder="e.g. EMP_001 (Optional)"
                                    readOnly={!!editingUser}
                                    className={editingUser ? "bg-muted font-mono text-xs" : ""}
                                />
                                {!editingUser && (
                                    <p className="text-xs text-muted-foreground">
                                        Leave empty to auto-generate a UUID.
                                    </p>
                                )}
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="external_id">External ID</Label>
                                <Input
                                    id="external_id"
                                    type="text"
                                    value={formData.external_id || ''}
                                    onChange={(e) => setFormData({ ...formData, external_id: e.target.value })}
                                    placeholder="e.g. platform_user_123 (Optional)"
                                />
                                <p className="text-xs text-muted-foreground">
                                    Your platform's user identifier. Used for SSE connections and cross-system lookups.
                                </p>
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="full_name">Full Name</Label>
                                <Input
                                    id="full_name"
                                    type="text"
                                    value={formData.full_name || ''}
                                    onChange={(e) => setFormData({ ...formData, full_name: e.target.value })}
                                    placeholder="John Doe"
                                />
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="email">Email</Label>
                                <Input
                                    id="email"
                                    type="email"
                                    value={formData.email || ''}
                                    onChange={(e) => setFormData({ ...formData, email: e.target.value })}
                                    placeholder="user@example.com"
                                />
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="phone">Phone Number</Label>
                                <PhoneInput
                                    key={editingUser === null ? 'create' : 'edit:' + editingUser}
                                    id="phone"
                                    value={formData.phone || ''}
                                    onChange={(value) => setFormData({ ...formData, phone: value })}
                                    placeholder="555 0100"
                                />
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="language">Language</Label>
                                <Select
                                    value={formData.language || 'en'}
                                    onValueChange={(v) => setFormData({ ...formData, language: v })}
                                >
                                    <SelectTrigger id="language" className="w-full min-w-0 min-h-11 data-[size=default]:h-auto whitespace-normal text-left [overflow-wrap:anywhere] *:data-[slot=select-value]:line-clamp-none">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent position="popper" align="start" collisionPadding={12} className="w-(--radix-select-trigger-width) [&_[role=option]]:min-h-11 [&_[role=option]]:[overflow-wrap:anywhere]">
                                        {LANGUAGES.map(l => (
                                            <SelectItem key={l.code} value={l.code}>{l.label} ({l.code})</SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="timezone">Timezone</Label>
                                <Select
                                    value={formData.timezone || getBrowserTimezone()}
                                    onValueChange={(v) => setFormData({ ...formData, timezone: v })}
                                >
                                    <SelectTrigger id="timezone" className="w-full min-w-0 min-h-11 data-[size=default]:h-auto whitespace-normal text-left [overflow-wrap:anywhere] *:data-[slot=select-value]:line-clamp-none">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent position="popper" align="start" collisionPadding={12} className="w-(--radix-select-trigger-width) [&_[role=option]]:min-h-11 [&_[role=option]]:[overflow-wrap:anywhere]">
                                        {getTimezones().map(tz => (
                                            <SelectItem key={tz} value={tz}>{tz}</SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                            </div>

                            <div className="col-span-full space-y-3">
                                <Label className="block mb-2">Preferences</Label>
                                <div className="grid grid-cols-1 gap-x-4 gap-y-1 sm:grid-cols-2 xl:grid-cols-4">
                                    <div className="flex items-center space-x-2">
                                        <Checkbox
                                            id="email_enabled"
                                            checked={formData.preferences?.email_enabled ?? 'indeterminate'}
                                            onCheckedChange={(checked) => setFormData({
                                                ...formData,
                                                preferences: { ...formData.preferences, email_enabled: !!checked }
                                            })}
                                        />
                                        <Label htmlFor="email_enabled" className="cursor-pointer">Email Enabled</Label>
                                    </div>
                                    <div className="flex items-center space-x-2">
                                        <Checkbox
                                            id="push_enabled"
                                            checked={formData.preferences?.push_enabled ?? 'indeterminate'}
                                            onCheckedChange={(checked) => setFormData({
                                                ...formData,
                                                preferences: { ...formData.preferences, push_enabled: !!checked }
                                            })}
                                        />
                                        <Label htmlFor="push_enabled" className="cursor-pointer">Push Enabled</Label>
                                    </div>
                                    <div className="flex items-center space-x-2">
                                        <Checkbox
                                            id="sms_enabled"
                                            checked={formData.preferences?.sms_enabled ?? 'indeterminate'}
                                            onCheckedChange={(checked) => setFormData({
                                                ...formData,
                                                preferences: { ...formData.preferences, sms_enabled: !!checked }
                                            })}
                                        />
                                        <Label htmlFor="sms_enabled" className="cursor-pointer">SMS Enabled</Label>
                                    </div>
                                    <div className="flex items-center space-x-2">
                                        <Checkbox
                                            id="dnd"
                                            checked={formData.preferences?.dnd ?? false}
                                            onCheckedChange={(checked) => setFormData({
                                                ...formData,
                                                preferences: { ...formData.preferences, dnd: !!checked }
                                            })}
                                        />
                                        <Label htmlFor="dnd" className="cursor-pointer">Do Not Disturb</Label>
                                    </div>
                                </div>

                                <p className="text-xs text-muted-foreground">A dash uses your application's default for that channel. Click to set a preference for this subscriber.</p>
                                <div className="mt-4 border-t border-border pt-4">
                                    <div className="flex items-center space-x-2 mb-2">
                                        <Checkbox
                                            id="quiet_hours_enabled"
                                            checked={formData.preferences?.quiet_hours?.enabled ?? false}
                                            onCheckedChange={(checked) => setFormData({
                                                ...formData,
                                                preferences: {
                                                    ...formData.preferences,
                                                    quiet_hours: {
                                                        enabled: !!checked,
                                                        start: formData.preferences?.quiet_hours?.start ?? '',
                                                        end: formData.preferences?.quiet_hours?.end ?? '',
                                                    }
                                                }
                                            })}
                                        />
                                        <Label htmlFor="quiet_hours_enabled" className="font-semibold cursor-pointer">Quiet Hours</Label>
                                    </div>

                                    {formData.preferences?.quiet_hours?.enabled && (
                                        <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">
                                            <div className="space-y-1">
                                                <Label htmlFor="quiet_start" className="text-xs">Start Time</Label>
                                                <Input
                                                    id="quiet_start"
                                                    type="time"
                                                    className="w-full min-w-0"
                                                    value={formData.preferences?.quiet_hours?.start || ''}
                                                    onChange={(e) => setFormData({
                                                        ...formData,
                                                        preferences: {
                                                            ...formData.preferences,
                                                            quiet_hours: {
                                                                enabled: formData.preferences?.quiet_hours?.enabled ?? false,
                                                                start: e.target.value,
                                                                end: formData.preferences?.quiet_hours?.end ?? '',
                                                            }
                                                        }
                                                    })}
                                                />
                                            </div>
                                            <div className="space-y-1">
                                                <Label htmlFor="quiet_end" className="text-xs">End Time</Label>
                                                <Input
                                                    id="quiet_end"
                                                    type="time"
                                                    className="w-full min-w-0"
                                                    value={formData.preferences?.quiet_hours?.end || ''}
                                                    onChange={(e) => setFormData({
                                                        ...formData,
                                                        preferences: {
                                                            ...formData.preferences,
                                                            quiet_hours: {
                                                                enabled: formData.preferences?.quiet_hours?.enabled ?? false,
                                                                start: formData.preferences?.quiet_hours?.start ?? '',
                                                                end: e.target.value,
                                                            }
                                                        }
                                                    })}
                                                />
                                            </div>
                                        </div>
                                    )}
                                </div>
                            </div>
                        </div>
                        <div className="flex justify-end mt-6">
                            <Button type="submit" className="max-lg:min-h-11">{savingUser ? 'Saving...' : editingUser ? 'Update User' : 'Create User'}</Button>
                        </div>
                        </fieldset>
                    </form>
                )}

                {isInitialLoad ? (
                    <p className="text-muted-foreground text-center py-8 text-sm">Loading users...</p>
                ) : loading && users.length === 0 ? (
                    <p className="text-muted-foreground text-center py-8 text-sm">Searching...</p>
                ) : users.length === 0 ? (
                    <p className="text-muted-foreground text-center py-8 text-sm">
                        {debouncedSearch.trim()
                            ? 'No users match your search.'
                            : 'No users found for this application.'}
                    </p>
                ) : (
                    <div className="overflow-x-auto">
                        <Table className="max-md:block">
                            <TableHeader className="max-md:sr-only">
                                <TableRow>
                                    <TableHead>Email</TableHead>
                                    <TableHead>Name</TableHead>
                                    <TableHead>Phone</TableHead>
                                    <TableHead>Language</TableHead>
                                    <TableHead>Quiet Hours</TableHead>
                                    <TableHead>Actions</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody className="max-md:block">
                                {users.map((user) => {
                                    const linked = Boolean(user.app_id && user.app_id !== appId);
                                    return (
                                        <TableRow key={user.user_id} className="max-md:grid max-md:grid-cols-2 max-md:py-2 [&>td]:whitespace-normal [&>td]:[overflow-wrap:anywhere] max-md:[&>td]:px-1 max-md:[&>td]:py-1">
                                            <TableCell className="col-span-full font-medium">
                                                <span aria-hidden="true" className="block text-xs font-normal text-muted-foreground md:hidden">Email</span>
                                                {user.email || '-'}
                                                {linked && <span className="block text-xs font-normal text-muted-foreground">Linked · read-only</span>}
                                            </TableCell>
                                            <TableCell className="col-span-full">
                                                <span aria-hidden="true" className="block text-xs text-muted-foreground md:hidden">Name</span>
                                                {user.full_name || '-'}
                                            </TableCell>
                                            <TableCell className="col-span-full">
                                                <span aria-hidden="true" className="block text-xs text-muted-foreground md:hidden">Phone</span>
                                                {user.phone || '-'}
                                            </TableCell>
                                            <TableCell>
                                                <span aria-hidden="true" className="block text-xs text-muted-foreground md:hidden">Language</span>
                                                {user.language || 'en'}
                                            </TableCell>
                                            <TableCell>
                                                <span aria-hidden="true" className="block text-xs text-muted-foreground md:hidden">Quiet Hours</span>
                                                {user.preferences?.quiet_hours?.enabled ? (
                                                    <span className="text-xs text-amber-600 font-medium">
                                                        {user.preferences.quiet_hours.start || '?'} – {user.preferences.quiet_hours.end || '?'}
                                                    </span>
                                                ) : (
                                                    <span className="text-xs text-muted-foreground">Off</span>
                                                )}
                                            </TableCell>
                                            <TableCell className="col-span-full max-md:empty:hidden">
                                                {canWrite && !linked && (
                                                    <div className="flex items-center gap-2 max-md:justify-end">
                                                        <button
                                                            onClick={() => handleEditClick(user)}
                                                            disabled={savingUser || editingUser === user.user_id}
                                                            aria-label={`Edit subscriber ${user.full_name || user.email || user.user_id}`}
                                                            title="Edit subscriber"
                                                            className="inline-flex size-11 shrink-0 items-center justify-center rounded-md text-foreground hover:bg-muted disabled:opacity-50"
                                                        >
                                                            <Edit className="h-4 w-4 inline" />
                                                        </button>
                                                        <button
                                                            onClick={() => handleDeleteUser(user)}
                                                            disabled={savingUser}
                                                            aria-label={`Delete subscriber ${user.full_name || user.email || user.user_id}`}
                                                            title="Delete subscriber"
                                                            className="inline-flex size-11 shrink-0 items-center justify-center rounded-md text-destructive hover:bg-destructive/10"
                                                        >
                                                            <Trash2 className="h-4 w-4 inline" />
                                                        </button>
                                                    </div>
                                                )}
                                            </TableCell>
                                        </TableRow>
                                    );
                                })}
                            </TableBody>
                        </Table>
                    </div>
                )}
                <Pagination
                    currentPage={page}
                    totalItems={totalCount}
                    pageSize={pageSize}
                    onPageChange={setPage}
                />

                <ConfirmDeleteDialog
                    open={canWrite && !!deleteTarget}
                    onOpenChange={(open) => { if (!open) setDeleteTarget(null); }}
                    title="Delete User"
                    description={deleteTarget ? `Delete user ${deleteTarget.email || deleteTarget.user_id}?` : 'Delete this user?'}
                    confirmLabel="Delete"
                    confirmVariant="destructive"
                    loading={deleteLoading}
                    onConfirm={handleConfirmDeleteUser}
                />
            </CardContent>
        </Card>
    );
};

export default AppUsers;

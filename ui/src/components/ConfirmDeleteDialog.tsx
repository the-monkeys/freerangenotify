import React from 'react';
import { Loader2 } from 'lucide-react';
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from './ui/dialog';
import { Button } from './ui/button';

interface ConfirmDeleteDialogProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	title: string;
	description: string;
	confirmLabel?: string;
	cancelLabel?: string;
	confirmVariant?: 'destructive' | 'default';
	loading?: boolean;
	fallbackFocusRef?: React.RefObject<HTMLElement | null>;
	onConfirm: () => void | Promise<void>;
}

const ConfirmDeleteDialog: React.FC<ConfirmDeleteDialogProps> = ({
	open,
	onOpenChange,
	title,
	description,
	confirmLabel = 'Delete',
	cancelLabel = 'Cancel',
	confirmVariant = 'destructive',
	loading = false,
	fallbackFocusRef,
	onConfirm,
}) => {
	const openerRef = React.useRef<HTMLElement | null>(null);
	const handleOpenAutoFocus = () => {
		const active = document.activeElement;
		openerRef.current = active instanceof HTMLElement && active !== document.body ? active : null;
	};
	const handleCloseAutoFocus = (event: Event) => {
		const opener = openerRef.current;
		openerRef.current = null;
		const target = opener?.isConnected ? opener : fallbackFocusRef?.current;
		if (target?.isConnected) {
			event.preventDefault();
			target.focus();
		}
	};

	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent className="max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] grid-cols-1 overflow-y-auto [overflow-wrap:anywhere] sm:max-w-md rounded-md border border-border/70 p-5 shadow-lg" showCloseButton={false}
				onOpenAutoFocus={handleOpenAutoFocus} onCloseAutoFocus={handleCloseAutoFocus}>
				<DialogHeader className="gap-1.5">
					<DialogTitle className="text-[15px] font-semibold tracking-tight">{title}</DialogTitle>
					<DialogDescription className="text-sm leading-5 text-muted-foreground/90">{description}</DialogDescription>
				</DialogHeader>
				<DialogFooter
					className="mx-0 mb-0 rounded-none border-0 bg-transparent p-0 pt-4 flex-row flex-wrap justify-end gap-2"
					showCloseButton={false}
				>
					<Button
						type="button"
						variant="outline"
						className="min-h-11 rounded-md"
						onClick={() => onOpenChange(false)}
						disabled={loading}
					>
						{cancelLabel}
					</Button>
					<Button
						type="button"
						variant={confirmVariant === 'destructive' ? 'destructive' : 'default'}
						className="min-h-11 rounded-md"
						onClick={onConfirm}
						disabled={loading}
					>
						{loading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
						{confirmLabel}
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
};

export default ConfirmDeleteDialog;

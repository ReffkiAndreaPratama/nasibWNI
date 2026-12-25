import { mediaUrl } from '@/lib/api';
import type { PublicUser } from '@/lib/types';

export function Avatar({ user, size = 40 }: { user: Pick<PublicUser, 'displayName' | 'avatarKey'>; size?: number }) {
  const style = { width: size, height: size };
  if (user.avatarKey) {
    return (
      <img
        src={mediaUrl(user.avatarKey)}
        alt={`Foto profil ${user.displayName}`}
        style={style}
        className="shrink-0 rounded-full object-cover"
      />
    );
  }
  return (
    <span
      style={style}
      className="flex shrink-0 items-center justify-center rounded-full bg-brand-soft font-bold text-brand"
      aria-label={`Avatar ${user.displayName}`}
    >
      {user.displayName.slice(0, 1).toUpperCase()}
    </span>
  );
}

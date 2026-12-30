import { proxy } from '../../lib/proxy.mjs';

export const dynamic = 'force-dynamic';
export const runtime = 'nodejs';

export { proxy as GET, proxy as HEAD, proxy as POST, proxy as PUT, proxy as PATCH, proxy as DELETE, proxy as OPTIONS };

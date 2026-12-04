export declare global {
  interface Token extends BaseModel {
    name?: string;
    prefix?: string;
    kind?: 'api' | 'legacy';
    scope?: 'read' | 'run' | 'manage' | 'full';
    spider_ids?: string[];
    status?: string;
    expires_at?: string;
    last_used_at?: string;
    revoked_at?: string;
  }
}

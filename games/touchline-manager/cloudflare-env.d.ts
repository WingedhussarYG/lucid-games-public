declare namespace Cloudflare {
  interface Env {
    DEVELOPER_BOOTSTRAP_EMAIL?: string;
    DB?: D1Database;
    BUCKET?: R2Bucket;
  }
}

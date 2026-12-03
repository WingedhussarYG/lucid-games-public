declare namespace Cloudflare {
  interface Env {
    DB?: D1Database;
    BUCKET?: R2Bucket;
    DEVELOPER_BOOTSTRAP_EMAIL?: string;
  }
}

-- 初始化数据库 schema
-- 保险理赔系统

-- 保单表
CREATE TABLE IF NOT EXISTS policies (
    id SERIAL PRIMARY KEY,
    policy_no VARCHAR(64) UNIQUE NOT NULL,
    customer_id VARCHAR(64) NOT NULL,
    customer_name VARCHAR(128) NOT NULL,
    product_type VARCHAR(64) NOT NULL,
    coverage_amount NUMERIC(15, 2) NOT NULL DEFAULT 0,
    effective_date DATE NOT NULL,
    expiry_date DATE NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    covered_risks TEXT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 理赔单表
CREATE TABLE IF NOT EXISTS claims (
    id SERIAL PRIMARY KEY,
    claim_no VARCHAR(64) UNIQUE NOT NULL,
    policy_id INTEGER NOT NULL REFERENCES policies(id),
    policy_no VARCHAR(64) NOT NULL,
    customer_id VARCHAR(64) NOT NULL,
    customer_name VARCHAR(128) NOT NULL,
    accident_type VARCHAR(64) NOT NULL,
    accident_date DATE NOT NULL,
    claim_amount NUMERIC(15, 2) NOT NULL,
    description TEXT,
    submitter_id VARCHAR(64) NOT NULL,
    submitter_name VARCHAR(128) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    review_result VARCHAR(32),
    review_remark TEXT,
    reviewed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 理赔审核日志表
CREATE TABLE IF NOT EXISTS claim_review_logs (
    id SERIAL PRIMARY KEY,
    claim_id INTEGER NOT NULL REFERENCES claims(id),
    rule_code VARCHAR(64) NOT NULL,
    rule_name VARCHAR(128) NOT NULL,
    passed BOOLEAN NOT NULL,
    detail TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 索引
CREATE INDEX IF NOT EXISTS idx_claims_policy_no ON claims(policy_no);
CREATE INDEX IF NOT EXISTS idx_claims_status ON claims(status);
CREATE INDEX IF NOT EXISTS idx_claims_created_at ON claims(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_claim_review_logs_claim_id ON claim_review_logs(claim_id);
CREATE INDEX IF NOT EXISTS idx_policies_policy_no ON policies(policy_no);

-- 插入测试保单数据
INSERT INTO policies (policy_no, customer_id, customer_name, product_type, coverage_amount, effective_date, expiry_date, status, covered_risks)
VALUES 
    ('POL20240001', 'CUST001', '张三', 'health', 500000.00, '2024-01-01', '2025-12-31', 'active', ARRAY['illness', 'accident', 'hospital']),
    ('POL20240002', 'CUST002', '李四', 'auto', 200000.00, '2024-03-01', '2025-02-28', 'active', ARRAY['collision', 'scratch', 'theft']),
    ('POL20240003', 'CUST003', '王五', 'life', 1000000.00, '2023-06-01', '2024-05-31', 'expired', ARRAY['death', 'disability']),
    ('POL20240004', 'CUST004', '赵六', 'property', 300000.00, '2024-06-01', '2025-05-31', 'active', ARRAY['fire', 'flood', 'theft']);

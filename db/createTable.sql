-- 如果表已存在，先删除（慎用）
-- DROP TABLE IF EXISTS layout_templates;

CREATE TABLE layout_templates (
    id SERIAL PRIMARY KEY,
    
    -- 业务ID，用于代码中引用，如 "tom_ford_style_01"
    layout_id VARCHAR(100) UNIQUE NOT NULL, 
    
    -- 模板名称，用于后台管理展示
    name VARCHAR(100), 
    
    -- 核心：存储您刚才发的那种完整的 JSON 对象
    structure_data JSONB NOT NULL, 
    
    -- 预览图链接（可选）
    preview_url VARCHAR(255),
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 创建一个索引，加速查询（例如：查询所有包含 'promo_tag' 的模板）
CREATE INDEX idx_layout_structure ON layout_templates USING gin (structure_data);
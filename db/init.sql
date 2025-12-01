-- db/init.sql

CREATE TABLE IF NOT EXISTS layout_templates (
    id SERIAL PRIMARY KEY,
    layout_id VARCHAR(100) UNIQUE NOT NULL,
    name VARCHAR(100),
    structure_data JSONB NOT NULL, -- 存储核心 JSON
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 插入您确认的结构数据
INSERT INTO layout_templates (layout_id, name, structure_data) 
VALUES (
    'tom_ford_style_001',
    'Tom Ford 经典非对称构图',
    '{
      "image_id": "tom_ford_lipstick_promo_001",
      "layout_style": "asymmetric_product_gift_split",
      "width": 800,
      "height": 1066,
      "elements": [
        {
          "label": "title_main",
          "cn_name": "顶部文案区(含Logo)",
          "box_normalized": [0.20, 0.12, 0.60, 0.16],
          "description": "包含TOM FORD Logo及''禁忌香草''系列标题，居中对齐"
        },
        {
          "label": "product_main",
          "cn_name": "核心产品",
          "box_normalized": [0.15, 0.33, 0.20, 0.55],
          "description": "口红主体，细长型，位于左侧三分之一处，垂直构图"
        },
        {
          "label": "graphic_shape",
          "cn_name": "装饰图形",
          "box_normalized": [0.00, 0.51, 1.00, 0.10],
          "description": "横穿画面的红色模糊光束/线条，位于垂直中轴线附近"
        },
        {
          "label": "promo_tag",
          "cn_name": "促销标签文案",
          "box_normalized": [0.45, 0.65, 0.45, 0.05],
          "description": "‘新会员至高享2件礼’ 文字区域"
        },
        {
          "label": "product_accessory",
          "cn_name": "附属产品/赠品",
          "box_normalized": [0.42, 0.71, 0.50, 0.18],
          "description": "右下角的礼盒、小样和卡包组合"
        },
        {
          "label": "specs_text",
          "cn_name": "底部说明文字",
          "box_normalized": [0.42, 0.90, 0.50, 0.03],
          "description": "最下方关于赠品内容的微小说明文字"
        }
      ]
    }'
) ON CONFLICT (layout_id) DO NOTHING;
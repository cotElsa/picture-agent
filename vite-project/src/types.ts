export interface LayoutElement {
    label: string;
    cn_name: string;
    box_normalized: [number, number, number, number];
    description: string;
}

export interface StructureData {
    image_id: string;
    width: number;
    height: number;
    elements: LayoutElement[];
}

export interface GenerateResponse {
    status: string;
    used_layout: string;
    final_prompt: string;
    image_url: string;
}
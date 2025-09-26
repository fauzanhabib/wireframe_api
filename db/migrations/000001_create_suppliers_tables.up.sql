CREATE TABLE blocked_suppliers (
    id SERIAL PRIMARY KEY,
    supplier_name VARCHAR(255) NOT NULL,
    supplier_category VARCHAR(255) NOT NULL,
    reason TEXT NOT NULL,
    status VARCHAR(20) DEFAULT 'blocked',
    created_at TIMESTAMP DEFAULT now()
);

CREATE TABLE supplier_documents (
    id SERIAL PRIMARY KEY,
    supplier_id INT REFERENCES blocked_suppliers(id) ON DELETE CASCADE,
    file_name VARCHAR(255),
    file_path VARCHAR(500),
    uploaded_at TIMESTAMP DEFAULT now()
);

CREATE TABLE supplier_history (
    id SERIAL PRIMARY KEY,
    supplier_id INT REFERENCES blocked_suppliers(id) ON DELETE CASCADE,
    action VARCHAR(50),
    note TEXT,
    created_at TIMESTAMP DEFAULT now()
);

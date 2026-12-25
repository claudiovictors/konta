CREATE DATABASE IF NOT EXISTS konta_db
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_general_ci;

USE konta_db;

-- ==========================================================
-- 1. UTILIZADORES
-- ==========================================================
CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- ==========================================================
-- 2. PERFIL / AVATAR
-- ==========================================================
CREATE TABLE IF NOT EXISTS profile (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    avatar VARCHAR(1000) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_profile_user (user_id),
    CONSTRAINT fk_profile_user
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- ==========================================================
-- 2.1 PREFERÊNCIAS DO UTILIZADOR
-- ==========================================================
CREATE TABLE IF NOT EXISTS user_preferences (
    user_id BIGINT UNSIGNED NOT NULL,
    currency VARCHAR(10) NOT NULL DEFAULT 'USD',
    language VARCHAR(10) NOT NULL DEFAULT 'en',
    date_format VARCHAR(20) NOT NULL DEFAULT 'YYYY-MM-DD',
    in_app_notifications TINYINT(1) NOT NULL DEFAULT 1,
    email_notifications TINYINT(1) NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id),
    CONSTRAINT fk_user_preferences_user
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- ==========================================================
-- 3. CATEGORIAS (RECEITAS / DESPESAS)
-- ==========================================================
CREATE TABLE IF NOT EXISTS categories (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    type ENUM('income', 'expense') NOT NULL DEFAULT 'expense',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_categories_name_type (name, type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- ==========================================================
-- 4. CONTAS / BANCOS DO UTILIZADOR
-- ==========================================================
CREATE TABLE IF NOT EXISTS accounts (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    name VARCHAR(100) NOT NULL,                 -- ex: "Banco BAI", "BFA Principal", "Dinheiro (Mão)"
    institution VARCHAR(100) DEFAULT NULL,      -- ex: "BAI", "BFA", "ATL", "CASH"
    account_type ENUM('bank', 'cash', 'wallet', 'savings') NOT NULL DEFAULT 'bank',
    opening_balance DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    current_balance DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    is_active TINYINT(1) NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_accounts_user_name (user_id, name),
    KEY idx_accounts_user_active (user_id, is_active),
    CONSTRAINT fk_accounts_user
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- ==========================================================
-- 5. MOVIMENTAÇÕES (RECEITAS E DESPESAS)
-- ==========================================================
CREATE TABLE IF NOT EXISTS transactions (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    account_id BIGINT UNSIGNED NULL,            -- NULL apenas se migrar registos antigos sem conta
    category_id BIGINT UNSIGNED NULL,
    type ENUM('income', 'expense') NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    transaction_date DATE NOT NULL,
    description VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY idx_transactions_user_date (user_id, transaction_date DESC, id DESC),
    KEY idx_transactions_account_date (account_id, transaction_date DESC),
    KEY idx_transactions_category (category_id),
    CONSTRAINT fk_transactions_user
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE,
    CONSTRAINT fk_transactions_account
        FOREIGN KEY (account_id) REFERENCES accounts(id)
        ON DELETE RESTRICT,
    CONSTRAINT fk_transactions_category
        FOREIGN KEY (category_id) REFERENCES categories(id)
        ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- ==========================================================
-- 6. TRANSFERÊNCIAS ENTRE CONTAS (SEM INFLAR RECEITA/DESPESA)
-- ==========================================================
CREATE TABLE IF NOT EXISTS account_transfers (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    from_account_id BIGINT UNSIGNED NOT NULL,
    to_account_id BIGINT UNSIGNED NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    fee DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    transfer_date DATE NOT NULL,
    description VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY idx_transfers_user_date (user_id, transfer_date DESC),
    KEY idx_transfers_from (from_account_id),
    KEY idx_transfers_to (to_account_id),
    CONSTRAINT fk_transfers_user
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE,
    CONSTRAINT fk_transfers_from_account
        FOREIGN KEY (from_account_id) REFERENCES accounts(id)
        ON DELETE RESTRICT,
    CONSTRAINT fk_transfers_to_account
        FOREIGN KEY (to_account_id) REFERENCES accounts(id)
        ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- ==========================================================
-- 8. ORÇAMENTOS MENSAIS POR CATEGORIA
-- ==========================================================
CREATE TABLE IF NOT EXISTS budgets (
   id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
   user_id BIGINT UNSIGNED NOT NULL,
   category_id BIGINT UNSIGNED NOT NULL,
   amount DECIMAL(15,2) NOT NULL DEFAULT 0.00,
   created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
   updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
   UNIQUE KEY uq_budgets_user_category (user_id, category_id),
   CONSTRAINT fk_budgets_user
       FOREIGN KEY (user_id) REFERENCES users(id)
       ON DELETE CASCADE,
   CONSTRAINT fk_budgets_category
       FOREIGN KEY (category_id) REFERENCES categories(id)
       ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- ==========================================================
-- 7. SEED DE CATEGORIAS
-- ==========================================================
INSERT IGNORE INTO categories (name, type) VALUES
-- Despesas
('Alimentação', 'expense'),
('Supermercado', 'expense'),
('Transporte', 'expense'),
('Combustível', 'expense'),
('Habitação', 'expense'),
('Água', 'expense'),
('Energia eléctrica', 'expense'),
('Internet e telefone', 'expense'),
('Saúde', 'expense'),
('Educação', 'expense'),
('Vestuário', 'expense'),
('Beleza e cuidados pessoais', 'expense'),
('Lazer e entretenimento', 'expense'),
('Restaurantes', 'expense'),
('Família', 'expense'),
('Crianças', 'expense'),
('Serviços domésticos', 'expense'),
('Manutenção da casa', 'expense'),
('Impostos e taxas', 'expense'),
('Dívidas e empréstimos', 'expense'),
('Ofertas e doações', 'expense'),
('Outros gastos', 'expense'),

-- Receitas
('Salário', 'income'),
('Negócios', 'income'),
('Freelance', 'income'),
('Investimentos', 'income'),
('Rendas', 'income'),
('Comissões', 'income'),
('Pensões', 'income'),
('Transferências recebidas', 'income'),
('Reembolsos', 'income'),
('Outros rendimentos', 'income');

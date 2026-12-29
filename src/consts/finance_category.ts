import type { PresetCategory } from '@/core/category.ts';

// financeapp preset categories, offered to pt-BR users when they initialize
// categories. Names are already in pt-BR and are not translated. Every primary
// category has at least one subcategory because transactions must use one.
// Icon ids come from ALL_CATEGORY_ICONS and colors from the 3-tone 50/30/20
// harmonic palette in ALL_CATEGORY_COLORS (petrol 2f4cc0, slate 27306b, amber f2b134).

export const FINANCEAPP_PRESET_CATEGORIES_LANGUAGE_TAG: string = 'pt-BR';

export const FINANCEAPP_EXPENSE_CATEGORIES: PresetCategory[] = [
    {
        name: 'Alimentação',
        categoryIconId: '1',
        color: '2f4cc0',
        subCategories: [
            { name: 'Mercado', categoryIconId: '5102', color: '2f4cc0' },
            { name: 'Restaurante', categoryIconId: '2', color: '2f4cc0' },
            { name: 'Delivery', categoryIconId: '10', color: '2f4cc0' },
            { name: 'Padaria e café', categoryIconId: '31', color: '2f4cc0' }
        ]
    },
    {
        name: 'Moradia',
        categoryIconId: '200',
        color: '27306b',
        subCategories: [
            { name: 'Aluguel', categoryIconId: '950', color: '27306b' },
            { name: 'Condomínio', categoryIconId: '290', color: '27306b' },
            { name: 'Manutenção', categoryIconId: '250', color: '27306b' }
        ]
    },
    {
        name: 'Contas da casa',
        categoryIconId: '231',
        color: 'f2b134',
        subCategories: [
            { name: 'Luz', categoryIconId: '231', color: 'f2b134' },
            { name: 'Água', categoryIconId: '270', color: 'f2b134' },
            { name: 'Gás', categoryIconId: '271', color: 'f2b134' },
            { name: 'Internet', categoryIconId: '440', color: 'f2b134' },
            { name: 'Celular', categoryIconId: '420', color: 'f2b134' }
        ]
    },
    {
        name: 'Transporte',
        categoryIconId: '330',
        color: '2f4cc0',
        subCategories: [
            { name: 'Combustível', categoryIconId: '341', color: '2f4cc0' },
            { name: 'App de transporte', categoryIconId: '320', color: '2f4cc0' },
            { name: 'Transporte público', categoryIconId: '310', color: '2f4cc0' },
            { name: 'Estacionamento', categoryIconId: '300', color: '2f4cc0' },
            { name: 'Manutenção do veículo', categoryIconId: '251', color: '2f4cc0' }
        ]
    },
    {
        name: 'Saúde e beleza',
        categoryIconId: '500',
        color: '27306b',
        subCategories: [
            { name: 'Farmácia', categoryIconId: '862', color: '27306b' },
            { name: 'Consultas', categoryIconId: '840', color: '27306b' },
            { name: 'Convênio médico', categoryIconId: '860', color: '27306b' },
            { name: 'Academia', categoryIconId: '510', color: '27306b' },
            { name: 'Salão e cosméticos', categoryIconId: '190', color: '27306b' },
            { name: 'Higiene pessoal', categoryIconId: '210', color: '27306b' }
        ]
    },
    {
        name: 'Assinaturas',
        categoryIconId: '450',
        color: '2f4cc0',
        subCategories: [
            { name: 'Streaming', categoryIconId: '550', color: '2f4cc0' },
            { name: 'Apps e serviços', categoryIconId: '1022', color: '2f4cc0' }
        ]
    },
    {
        name: 'Compras',
        categoryIconId: '5100',
        color: 'f2b134',
        subCategories: [
            { name: 'Roupas', categoryIconId: '110', color: 'f2b134' },
            { name: 'Eletrônicos', categoryIconId: '431', color: 'f2b134' },
            { name: 'Eletrodomésticos', categoryIconId: '232', color: 'f2b134' },
            { name: 'Móveis e decoração', categoryIconId: '220', color: 'f2b134' },
            { name: 'Presentes', categoryIconId: '710', color: 'f2b134' }
        ]
    },
    {
        name: 'Lazer',
        categoryIconId: '560',
        color: '2f4cc0',
        subCategories: [
            { name: 'Cinema e shows', categoryIconId: '552', color: '2f4cc0' },
            { name: 'Jogos', categoryIconId: '560', color: '2f4cc0' },
            { name: 'Bares e festas', categoryIconId: '32', color: '2f4cc0' }
        ]
    },
    {
        name: 'Viagens',
        categoryIconId: '390',
        color: '2f4cc0',
        subCategories: [
            { name: 'Passagens', categoryIconId: '390', color: '2f4cc0' },
            { name: 'Hospedagem', categoryIconId: '597', color: '2f4cc0' },
            { name: 'Passeios', categoryIconId: '590', color: '2f4cc0' }
        ]
    },
    {
        name: 'Educação',
        categoryIconId: '640',
        color: '27306b',
        subCategories: [
            { name: 'Cursos', categoryIconId: '660', color: '27306b' },
            { name: 'Livros', categoryIconId: '611', color: '27306b' },
            { name: 'Mensalidade', categoryIconId: '640', color: '27306b' }
        ]
    },
    {
        name: 'Pets',
        categoryIconId: '580',
        color: 'f2b134',
        subCategories: [
            { name: 'Ração', categoryIconId: '589', color: 'f2b134' },
            { name: 'Veterinário', categoryIconId: '840', color: 'f2b134' },
            { name: 'Banho e tosa', categoryIconId: '580', color: 'f2b134' }
        ]
    },
    {
        name: 'Impostos e taxas',
        categoryIconId: '970',
        color: '27306b',
        subCategories: [
            { name: 'IPTU/IPVA', categoryIconId: '950', color: '27306b' },
            { name: 'Taxas bancárias', categoryIconId: '900', color: '27306b' },
            { name: 'Imposto de renda', categoryIconId: '970', color: '27306b' }
        ]
    },
    {
        name: 'Impostos da empresa',
        categoryIconId: '970',
        color: '27306b',
        subCategories: [
            { name: 'DAS (MEI/Simples)', categoryIconId: '290', color: '27306b' },
            { name: 'INSS e FGTS', categoryIconId: '950', color: '27306b' },
            { name: 'Outros impostos', categoryIconId: '970', color: '27306b' },
            { name: 'Taxas e licenças', categoryIconId: '930', color: '27306b' }
        ]
    },
    {
        name: 'Empresa',
        categoryIconId: '2000',
        color: '2f4cc0',
        subCategories: [
            { name: 'Contador', categoryIconId: '920', color: '2f4cc0' },
            { name: 'Salários', categoryIconId: '2010', color: '2f4cc0' },
            { name: 'Fornecedores', categoryIconId: '471', color: '2f4cc0' },
            { name: 'Ferramentas e sistemas', categoryIconId: '1021', color: '2f4cc0' },
            { name: 'Marketing', categoryIconId: '5030', color: '2f4cc0' },
            { name: 'Aluguel e estrutura', categoryIconId: '201', color: '2f4cc0' },
            { name: 'Tarifas bancárias', categoryIconId: '900', color: '2f4cc0' }
        ]
    },
    {
        name: 'Imprevistos',
        categoryIconId: '211',
        color: '27306b',
        subCategories: [
            { name: 'Emergências', categoryIconId: '811', color: '27306b' },
            { name: 'Outros', categoryIconId: '211', color: '27306b' }
        ]
    }
];

export const FINANCEAPP_INCOME_CATEGORIES: PresetCategory[] = [
    {
        name: 'Salário',
        categoryIconId: '2010',
        color: '2f4cc0',
        subCategories: [
            { name: 'Salário', categoryIconId: '2010', color: '2f4cc0' },
            { name: 'VR/VA', categoryIconId: '1', color: '2f4cc0' }
        ]
    },
    {
        name: 'Pró-labore',
        categoryIconId: '2000',
        color: '27306b',
        subCategories: [
            { name: 'Pró-labore', categoryIconId: '2000', color: '27306b' }
        ]
    },
    {
        name: 'Empresa',
        categoryIconId: '2000',
        color: '2f4cc0',
        subCategories: [
            { name: 'Vendas', categoryIconId: '201', color: '2f4cc0' },
            { name: 'Serviços', categoryIconId: '252', color: '2f4cc0' }
        ]
    },
    {
        name: 'Rendimentos',
        categoryIconId: '2101',
        color: '2f4cc0',
        subCategories: [
            { name: 'Rendimentos', categoryIconId: '2101', color: '2f4cc0' }
        ]
    },
    {
        name: 'Reembolsos',
        categoryIconId: '920',
        color: '27306b',
        subCategories: [
            { name: 'Reembolsos', categoryIconId: '920', color: '27306b' }
        ]
    },
    {
        name: 'Outras entradas',
        categoryIconId: '3010',
        color: 'f2b134',
        subCategories: [
            { name: 'Outras entradas', categoryIconId: '3010', color: 'f2b134' }
        ]
    }
];

export const FINANCEAPP_TRANSFER_CATEGORIES: PresetCategory[] = [
    {
        name: 'Transferências',
        categoryIconId: '900',
        color: '8e8e93',
        subCategories: [
            { name: 'Entre contas', categoryIconId: '900', color: '8e8e93' },
            { name: 'Pagamento de fatura', categoryIconId: '980', color: '8e8e93' },
            { name: 'Guardar dinheiro', categoryIconId: '981', color: '8e8e93' },
            { name: 'Pró-labore', categoryIconId: '2000', color: '8e8e93' },
            { name: 'Distribuição de lucros', categoryIconId: '2101', color: '8e8e93' },
            { name: 'Empréstimos', categoryIconId: '910', color: '8e8e93' }
        ]
    }
];

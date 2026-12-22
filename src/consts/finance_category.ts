import type { PresetCategory } from '@/core/category.ts';

// financeapp preset categories, offered to pt-BR users when they initialize
// categories. Names are already in pt-BR and are not translated. Every primary
// category has at least one subcategory because transactions must use one.
// Icon ids come from ALL_CATEGORY_ICONS and colors from the 3-tone 50/30/20
// harmonic palette in ALL_CATEGORY_COLORS (petrol 0b7a8f, slate 3d5a6c, amber f2b134).

export const FINANCEAPP_PRESET_CATEGORIES_LANGUAGE_TAG: string = 'pt-BR';

export const FINANCEAPP_EXPENSE_CATEGORIES: PresetCategory[] = [
    {
        name: 'Alimentação',
        categoryIconId: '1',
        color: '0b7a8f',
        subCategories: [
            { name: 'Mercado', categoryIconId: '5102', color: '0b7a8f' },
            { name: 'Restaurante', categoryIconId: '2', color: '0b7a8f' },
            { name: 'Delivery', categoryIconId: '10', color: '0b7a8f' },
            { name: 'Padaria e café', categoryIconId: '31', color: '0b7a8f' }
        ]
    },
    {
        name: 'Moradia',
        categoryIconId: '200',
        color: '3d5a6c',
        subCategories: [
            { name: 'Aluguel', categoryIconId: '950', color: '3d5a6c' },
            { name: 'Condomínio', categoryIconId: '290', color: '3d5a6c' },
            { name: 'Manutenção', categoryIconId: '250', color: '3d5a6c' }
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
        color: '0b7a8f',
        subCategories: [
            { name: 'Combustível', categoryIconId: '341', color: '0b7a8f' },
            { name: 'App de transporte', categoryIconId: '320', color: '0b7a8f' },
            { name: 'Transporte público', categoryIconId: '310', color: '0b7a8f' },
            { name: 'Estacionamento', categoryIconId: '300', color: '0b7a8f' },
            { name: 'Manutenção do veículo', categoryIconId: '251', color: '0b7a8f' }
        ]
    },
    {
        name: 'Saúde e beleza',
        categoryIconId: '500',
        color: '3d5a6c',
        subCategories: [
            { name: 'Farmácia', categoryIconId: '862', color: '3d5a6c' },
            { name: 'Consultas', categoryIconId: '840', color: '3d5a6c' },
            { name: 'Academia', categoryIconId: '510', color: '3d5a6c' },
            { name: 'Salão e cosméticos', categoryIconId: '190', color: '3d5a6c' }
        ]
    },
    {
        name: 'Assinaturas',
        categoryIconId: '450',
        color: '0b7a8f',
        subCategories: [
            { name: 'Streaming', categoryIconId: '550', color: '0b7a8f' },
            { name: 'Apps e serviços', categoryIconId: '1022', color: '0b7a8f' }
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
        color: '0b7a8f',
        subCategories: [
            { name: 'Cinema e shows', categoryIconId: '552', color: '0b7a8f' },
            { name: 'Jogos', categoryIconId: '560', color: '0b7a8f' },
            { name: 'Bares e festas', categoryIconId: '32', color: '0b7a8f' }
        ]
    },
    {
        name: 'Viagens',
        categoryIconId: '390',
        color: '0b7a8f',
        subCategories: [
            { name: 'Passagens', categoryIconId: '390', color: '0b7a8f' },
            { name: 'Hospedagem', categoryIconId: '597', color: '0b7a8f' },
            { name: 'Passeios', categoryIconId: '590', color: '0b7a8f' }
        ]
    },
    {
        name: 'Educação',
        categoryIconId: '640',
        color: '3d5a6c',
        subCategories: [
            { name: 'Cursos', categoryIconId: '660', color: '3d5a6c' },
            { name: 'Livros', categoryIconId: '611', color: '3d5a6c' },
            { name: 'Mensalidade', categoryIconId: '640', color: '3d5a6c' }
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
        color: '3d5a6c',
        subCategories: [
            { name: 'IPTU/IPVA', categoryIconId: '950', color: '3d5a6c' },
            { name: 'Taxas bancárias', categoryIconId: '900', color: '3d5a6c' },
            { name: 'Imposto de renda', categoryIconId: '970', color: '3d5a6c' }
        ]
    },
    {
        name: 'Empresa',
        categoryIconId: '2000',
        color: '0b7a8f',
        subCategories: [
            { name: 'DAS (MEI/Simples)', categoryIconId: '290', color: '0b7a8f' },
            { name: 'Fornecedores', categoryIconId: '471', color: '0b7a8f' },
            { name: 'Ferramentas e sistemas', categoryIconId: '1021', color: '0b7a8f' }
        ]
    },
    {
        name: 'Imprevistos',
        categoryIconId: '211',
        color: '3d5a6c',
        subCategories: [
            { name: 'Emergências', categoryIconId: '811', color: '3d5a6c' },
            { name: 'Outros', categoryIconId: '211', color: '3d5a6c' }
        ]
    }
];

export const FINANCEAPP_INCOME_CATEGORIES: PresetCategory[] = [
    {
        name: 'Salário',
        categoryIconId: '2010',
        color: '0b7a8f',
        subCategories: [
            { name: 'Salário', categoryIconId: '2010', color: '0b7a8f' }
        ]
    },
    {
        name: 'Pró-labore',
        categoryIconId: '2000',
        color: '3d5a6c',
        subCategories: [
            { name: 'Pró-labore', categoryIconId: '2000', color: '3d5a6c' }
        ]
    },
    {
        name: 'Empresa',
        categoryIconId: '2000',
        color: '0b7a8f',
        subCategories: [
            { name: 'Faturamento', categoryIconId: '2000', color: '0b7a8f' }
        ]
    },
    {
        name: 'Rendimentos',
        categoryIconId: '2101',
        color: '0b7a8f',
        subCategories: [
            { name: 'Rendimentos', categoryIconId: '2101', color: '0b7a8f' }
        ]
    },
    {
        name: 'Reembolsos',
        categoryIconId: '920',
        color: '3d5a6c',
        subCategories: [
            { name: 'Reembolsos', categoryIconId: '920', color: '3d5a6c' }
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

import type { PresetCategory } from '@/core/category.ts';

// financeapp preset categories, offered to pt-BR users when they initialize
// categories. Names are already in pt-BR and are not translated. Every primary
// category has at least one subcategory because transactions must use one.
// Icon ids come from ALL_CATEGORY_ICONS and colors from ALL_CATEGORY_COLORS;
// expense categories never use a green color.

export const FINANCEAPP_PRESET_CATEGORIES_LANGUAGE_TAG: string = 'pt-BR';

export const FINANCEAPP_EXPENSE_CATEGORIES: PresetCategory[] = [
    {
        name: 'Alimentação',
        categoryIconId: '1',
        color: 'ff6b22',
        subCategories: [
            { name: 'Mercado', categoryIconId: '5102', color: 'ff6b22' },
            { name: 'Restaurante', categoryIconId: '2', color: 'ff6b22' },
            { name: 'Delivery', categoryIconId: '10', color: 'ff6b22' },
            { name: 'Padaria e café', categoryIconId: '31', color: 'ff6b22' }
        ]
    },
    {
        name: 'Moradia',
        categoryIconId: '200',
        color: '673ab7',
        subCategories: [
            { name: 'Aluguel', categoryIconId: '950', color: '673ab7' },
            { name: 'Condomínio', categoryIconId: '290', color: '673ab7' },
            { name: 'Manutenção', categoryIconId: '250', color: '673ab7' }
        ]
    },
    {
        name: 'Contas da casa',
        categoryIconId: '231',
        color: 'ffcc00',
        subCategories: [
            { name: 'Luz', categoryIconId: '231', color: 'ffcc00' },
            { name: 'Água', categoryIconId: '270', color: 'ffcc00' },
            { name: 'Gás', categoryIconId: '271', color: 'ffcc00' },
            { name: 'Internet', categoryIconId: '440', color: 'ffcc00' },
            { name: 'Celular', categoryIconId: '420', color: 'ffcc00' }
        ]
    },
    {
        name: 'Transporte',
        categoryIconId: '330',
        color: '2196f3',
        subCategories: [
            { name: 'Combustível', categoryIconId: '341', color: '2196f3' },
            { name: 'App de transporte', categoryIconId: '320', color: '2196f3' },
            { name: 'Transporte público', categoryIconId: '310', color: '2196f3' },
            { name: 'Estacionamento', categoryIconId: '300', color: '2196f3' },
            { name: 'Manutenção do veículo', categoryIconId: '251', color: '2196f3' }
        ]
    },
    {
        name: 'Saúde e beleza',
        categoryIconId: '500',
        color: 'ff3b30',
        subCategories: [
            { name: 'Farmácia', categoryIconId: '862', color: 'ff3b30' },
            { name: 'Consultas', categoryIconId: '840', color: 'ff3b30' },
            { name: 'Academia', categoryIconId: '510', color: 'ff3b30' },
            { name: 'Salão e cosméticos', categoryIconId: '190', color: 'ff3b30' }
        ]
    },
    {
        name: 'Assinaturas',
        categoryIconId: '450',
        color: '9c27b0',
        subCategories: [
            { name: 'Streaming', categoryIconId: '550', color: '9c27b0' },
            { name: 'Apps e serviços', categoryIconId: '1022', color: '9c27b0' }
        ]
    },
    {
        name: 'Compras',
        categoryIconId: '5100',
        color: 'ff9500',
        subCategories: [
            { name: 'Roupas', categoryIconId: '110', color: 'ff9500' },
            { name: 'Eletrônicos', categoryIconId: '431', color: 'ff9500' },
            { name: 'Eletrodomésticos', categoryIconId: '232', color: 'ff9500' },
            { name: 'Móveis e decoração', categoryIconId: '220', color: 'ff9500' },
            { name: 'Presentes', categoryIconId: '710', color: 'ff9500' }
        ]
    },
    {
        name: 'Lazer',
        categoryIconId: '560',
        color: '5ac8fa',
        subCategories: [
            { name: 'Cinema e shows', categoryIconId: '552', color: '5ac8fa' },
            { name: 'Jogos', categoryIconId: '560', color: '5ac8fa' },
            { name: 'Bares e festas', categoryIconId: '32', color: '5ac8fa' }
        ]
    },
    {
        name: 'Viagens',
        categoryIconId: '390',
        color: '2196f3',
        subCategories: [
            { name: 'Passagens', categoryIconId: '390', color: '2196f3' },
            { name: 'Hospedagem', categoryIconId: '597', color: '2196f3' },
            { name: 'Passeios', categoryIconId: '590', color: '2196f3' }
        ]
    },
    {
        name: 'Educação',
        categoryIconId: '640',
        color: '673ab7',
        subCategories: [
            { name: 'Cursos', categoryIconId: '660', color: '673ab7' },
            { name: 'Livros', categoryIconId: '611', color: '673ab7' },
            { name: 'Mensalidade', categoryIconId: '640', color: '673ab7' }
        ]
    },
    {
        name: 'Pets',
        categoryIconId: '580',
        color: 'ff6b22',
        subCategories: [
            { name: 'Ração', categoryIconId: '589', color: 'ff6b22' },
            { name: 'Veterinário', categoryIconId: '840', color: 'ff6b22' },
            { name: 'Banho e tosa', categoryIconId: '580', color: 'ff6b22' }
        ]
    },
    {
        name: 'Impostos e taxas',
        categoryIconId: '970',
        color: '8e8e93',
        subCategories: [
            { name: 'IPTU/IPVA', categoryIconId: '950', color: '8e8e93' },
            { name: 'Taxas bancárias', categoryIconId: '900', color: '8e8e93' },
            { name: 'Imposto de renda', categoryIconId: '970', color: '8e8e93' }
        ]
    },
    {
        name: 'Empresa',
        categoryIconId: '2000',
        color: 'ff2d55',
        subCategories: [
            { name: 'DAS (MEI/Simples)', categoryIconId: '290', color: 'ff2d55' },
            { name: 'Fornecedores', categoryIconId: '471', color: 'ff2d55' },
            { name: 'Ferramentas e sistemas', categoryIconId: '1021', color: 'ff2d55' }
        ]
    },
    {
        name: 'Imprevistos',
        categoryIconId: '211',
        color: '000000',
        subCategories: [
            { name: 'Emergências', categoryIconId: '811', color: '000000' },
            { name: 'Outros', categoryIconId: '211', color: '000000' }
        ]
    }
];

export const FINANCEAPP_INCOME_CATEGORIES: PresetCategory[] = [
    {
        name: 'Salário',
        categoryIconId: '2010',
        color: '4cd964',
        subCategories: [
            { name: 'Salário', categoryIconId: '2010', color: '4cd964' }
        ]
    },
    {
        name: 'Pró-labore',
        categoryIconId: '2000',
        color: '009688',
        subCategories: [
            { name: 'Pró-labore', categoryIconId: '2000', color: '009688' }
        ]
    },
    {
        name: 'Empresa',
        categoryIconId: '2000',
        color: '009688',
        subCategories: [
            { name: 'Faturamento', categoryIconId: '2000', color: '009688' }
        ]
    },
    {
        name: 'Rendimentos',
        categoryIconId: '2101',
        color: '4cd964',
        subCategories: [
            { name: 'Rendimentos', categoryIconId: '2101', color: '4cd964' }
        ]
    },
    {
        name: 'Reembolsos',
        categoryIconId: '920',
        color: '009688',
        subCategories: [
            { name: 'Reembolsos', categoryIconId: '920', color: '009688' }
        ]
    },
    {
        name: 'Outras entradas',
        categoryIconId: '3010',
        color: '4cd964',
        subCategories: [
            { name: 'Outras entradas', categoryIconId: '3010', color: '4cd964' }
        ]
    }
];

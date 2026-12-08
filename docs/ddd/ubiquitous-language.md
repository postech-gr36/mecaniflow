# Linguagem Ubíqua

Termos do domínio do MecaniFlow, baseados nas Domain Stories (`docs/domain-storytelling`) e no enunciado do Tech Challenge.

No código usamos o termo em inglês.

## Atores

- **Attendant → Atendente:** recebe o cliente e faz os cadastros na recepção.
- **Mechanic → Mecânico:** executa o serviço no veículo e usa as peças.
- **Customer → Cliente:** dono do veículo. Aprova o orçamento e acompanha a OS.
- **Administrator → Administrador:** usuário com acesso às APIs administrativas. É quem pode remover clientes e veículos.
- **System → Sistema:** o MecaniFlow. Salva os dados, baixa o estoque e calcula o tempo médio.

## Termos

- **Customer → Cliente:** pessoa ou empresa atendida, identificada por CPF ou CNPJ.
- **Vehicle → Veículo:** carro do cliente, com placa, marca, modelo e ano.
- **License Plate → Placa:** identificação do veículo. O formato é validado.
- **Service → Serviço:** o que a oficina oferece, como troca de óleo ou alinhamento, com preço e tempo estimado.
- **Service Catalog → Catálogo de Serviços:** lista dos serviços que a oficina oferece.
- **Service Order → Ordem de Serviço (OS):** registro do atendimento: cliente, veículo, serviços, peças, orçamento e status.
- **Part → Peça:** componente colocado no veículo, como um filtro.
- **Supply → Insumo:** material consumido no serviço, como óleo.
- **Stock Balance → Saldo de Estoque:** quantidade disponível de cada peça ou insumo.
- **Quote → Orçamento:** valor da OS calculado a partir dos serviços e peças. Enviado ao cliente para aprovação.
- **Average Service Time → Tempo Médio de Execução:** média de tempo entre o início e o fim do trabalho nas OS concluídas.
- **Removal → Remoção:** exclusão de um cliente ou veículo feita por um administrador, por exemplo a pedido do titular com base na LGPD. Os dados pessoais são apagados (anonimização), mas o registro continua existindo para não quebrar as OS ligadas a ele.
- **Removed Customer / Removed Vehicle → Cliente removido / Veículo removido:** registro que passou por uma remoção. Guarda quando foi removido e por qual administrador, e a OS mostra que o dado foi excluído do sistema por um administrador.

## Status da OS

- **Received → Recebida:** a OS foi aberta pelo atendente.
- **In Diagnosis → Em diagnóstico:** o mecânico está avaliando o veículo.
- **Awaiting Approval → Aguardando aprovação:** o orçamento foi enviado e espera a resposta do cliente.
- **In Execution → Em execução:** o orçamento foi aprovado e o serviço está sendo feito.
- **Finished → Finalizada:** o serviço foi concluído ou o orçamento foi recusado.
- **Delivered → Entregue:** o veículo foi devolvido ao cliente.

Sequência:

- pt-BR: Recebida → Em diagnóstico → Aguardando aprovação → Em execução → Finalizada → Entregue
- en-US: Received → In Diagnosis → Awaiting Approval → In Execution → Finished → Delivered

Se o orçamento for recusado, a OS vai de Aguardando aprovação direto para Finalizada e depois para Entregue.

## Regras

- O CPF ou CNPJ do cliente precisa ser válido e não pode estar repetido.
- O veículo fica ligado ao seu dono.
- Só um administrador pode remover um cliente ou veículo, e a remoção não pode ser desfeita.
- Na remoção, os dados pessoais são apagados: nome, CPF/CNPJ e contatos do cliente, e a placa do veículo. Marca, modelo e ano do veículo ficam.
- As OS de um cliente ou veículo removido continuam existindo e indicam que o dado foi excluído do sistema por um administrador, com a data da remoção.
- Remover um cliente também remove os veículos dele.
- Não dá para remover um cliente ou veículo que tenha OS ainda não Entregue.
- Um cliente ou veículo removido não aparece em listagens nem em buscas e não pode ser usado em novas OS.
- O serviço só sai do catálogo quando a oficina não o oferece mais.
- O estoque é atualizado quando chegam peças, quando há uma recontagem e quando peças são usadas em uma OS.
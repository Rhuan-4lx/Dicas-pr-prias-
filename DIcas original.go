tente usar post de aquisicao antes de usar seleniun (a sites com protecao entao verifique e tente burlar){em alguns sites ou paginas especificas e necenecessário que no poste contenha a pagina atual exemplo (uma pagina login / alem de envia os campos prenchidos para a url adequada e necessanecessário o envio da pagina atual por completo que contem os campos)}.
ao usar seleniun tente fazer tudo usando edge (facilita muito entre pcs{tentar auterar depois da dor de cabeca ja comece com ele})
use o maximo de threads no codigos {possiveis melhora o dempenho e evita parada total do seu prgrama caso alguma parte engasgar(ou seja coloque uma espera de timer evente entre as threads)}
se vc esta fazendo algo pra facilitar o proprio trampo crie algo como a baixo pois caso terceiro tente usar sera bloqueado (use o nome do seu pc como key, pois se seu script for usado em outra maquina nao esta cadastrada no seu webhook(que pod ser feito pelo google planilhas inclusive))(siga a orientaca da threads para isso)
([ melhorar key vericao{
	adicionara a funcao loop {
		key vefi{
			ira entrar em contato com web hook para verificar se o app pode iniciar{
				se negativo {retun}
				se positivo {
					inicia em um 2 thred uma vericao sao em loop da permicao de uso a cada 6h{
						se der permicao invalida {encerra o processo}
						se der valida { app run}
					
			kill processo{app closed}
					}
				}
			}
		}		
	}
}		)
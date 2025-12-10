#include <stdio.h>
#include <string.h>

int main()
{
    int numero = 20;
    
    switch (numero)
    {
        case 20:
            printf("Eh 20 \n");
            break;
        case 15:
            printf("Eh 15 \n");
            break;
        case 30:
            printf("Eh 30 \n");
            break;
        default:
            printf("Numero invalido \n");
            break;
    }

    return 0;
}
#include <stdio.h>

int main()
{
    int numeros[2][2] = {{1,2},{3,4}};
    int i = 0, c = 0;

    for(i=0;i < 2; i++)
    {
        for(c=0; c<2;c++)
        {
            printf("%d ", numeros[i][c]);
        }
        printf("\n");
    }
}
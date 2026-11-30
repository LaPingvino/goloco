// Dumps upstream's convertUnicodeToLoco for U+0080..U+FFFF as Go map entries
// (only the code points it changes). Built by gen.sh against ~/Projects/OpenLoco.
#include "Localisation/Conversion.h"
#include <cstdio>

int main()
{
    for (OpenLoco::Localisation::utf32_t u = 0x80; u <= 0xFFFF; u++)
    {
        uint8_t l = OpenLoco::Localisation::convertUnicodeToLoco(u);
        if (l == '?' || l == u)
            continue;
        std::printf("\t0x%X: %d,\n", (unsigned)u, l);
    }
}

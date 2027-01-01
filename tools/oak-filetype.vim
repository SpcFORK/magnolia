" Load from ftdetect/ when Vim's filetype detection is enabled.
augroup magnolia_filetype
  autocmd!
  autocmd BufRead,BufNewFile *.oak,*.ok,*.mag,*.mg setlocal filetype=oak
augroup END

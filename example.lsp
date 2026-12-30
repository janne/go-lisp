;; Incrementor w/ closure
(define inc (
  (lambda ()
    (define i 0)
    (lambda ()
      (set! i (+ i 1))
    )
  )
))
(display "Incrementor:")
(display (inc))
(display (inc))
(display (inc))
(display (inc))
(display (inc))

;; Recursive counter
(define loop (lambda (i)
  (display i)
  (if (> i 1) (loop (- i 1)))
))
(display "Loop:")
(loop 5)
